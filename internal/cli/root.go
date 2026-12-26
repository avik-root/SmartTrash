// Package cli defines the smarttrash command tree.
package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"

	"github.com/avik-root/SmartTrash/internal/app"
	"github.com/avik-root/SmartTrash/internal/auth"
	"github.com/avik-root/SmartTrash/internal/cleaner"
	"github.com/avik-root/SmartTrash/internal/config"
	"github.com/avik-root/SmartTrash/internal/history"
	"github.com/avik-root/SmartTrash/internal/platform"
	"github.com/avik-root/SmartTrash/internal/rules"
	"github.com/avik-root/SmartTrash/internal/safety"
	"github.com/avik-root/SmartTrash/internal/scanner"
	"github.com/avik-root/SmartTrash/internal/tui"
	"github.com/avik-root/SmartTrash/internal/util"
	"github.com/avik-root/SmartTrash/internal/web"
)

// Exit codes.
const (
	ExitOK      = 0
	ExitError   = 1
	ExitUsage   = 2
	ExitPartial = 3
	ExitSafety  = 4
)

// ExitError carries an exit code.
type exitErr struct {
	code int
	msg  string
}

func (e *exitErr) Error() string { return e.msg }

func fail(code int, format string, a ...any) error {
	return &exitErr{code: code, msg: fmt.Sprintf(format, a...)}
}

type globals struct {
	noColor       bool
	noAnim        bool
	allowElevated bool
}

// Execute runs the CLI and returns the process exit code.
func Execute() int {
	g := &globals{}
	root := newRoot(g)
	if err := root.Execute(); err != nil {
		var ee *exitErr
		if errors.As(err, &ee) {
			if ee.msg != "" {
				fmt.Fprintln(os.Stderr, "smarttrash: "+ee.msg)
			}
			return ee.code
		}
		fmt.Fprintln(os.Stderr, "smarttrash: "+err.Error())
		return ExitError
	}
	return ExitOK
}

func interactive() bool {
	return (isatty.IsTerminal(os.Stdout.Fd()) || isatty.IsCygwinTerminal(os.Stdout.Fd())) &&
		(isatty.IsTerminal(os.Stdin.Fd()) || isatty.IsCygwinTerminal(os.Stdin.Fd()))
}

func loadEnv(g *globals) (*app.Env, error) {
	env, err := app.Load()
	if err != nil {
		if env == nil {
			return nil, err
		}
		return nil, fail(ExitUsage, "%v", err)
	}
	if env.Info.Elevated && !g.allowElevated {
		return nil, fail(ExitSafety, "refusing to run as root/Administrator: a cleaner should never need it.\n"+
			"Run as your normal user, or pass --allow-elevated if you really mean it (all protections still apply).")
	}
	if env.Info.SudoUser != "" {
		fmt.Fprintln(os.Stderr, "warning: running under sudo; $HOME may not be your own home folder")
	}
	return env, nil
}

func tuiOpts(g *globals, env *app.Env) tui.Options {
	anim := env.Config().General.Animations && !g.noAnim && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb"
	return tui.Options{Animations: anim, NoColor: g.noColor || os.Getenv("NO_COLOR") != ""}
}

func newRoot(g *globals) *cobra.Command {
	root := &cobra.Command{
		Use:   "smarttrash",
		Short: "Interactive, safety-first junk cleaner for developers",
		Long: "SmartTrash finds regenerable developer junk (node_modules, build outputs, tool caches),\n" +
			"OS caches and high-storage folders, and lets you clean them interactively.\n" +
			"It identifies your OS first and never touches system or protected folders.\n" +
			"It asks before every deletion.\n\n" +
			"Built by " + app.Author + " (" + strings.TrimPrefix(app.Site, "https://") + ") · " + app.Repo,
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       app.Version + " · built by " + app.Author + " · " + strings.TrimPrefix(app.Site, "https://"),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !interactive() {
				return cmd.Help()
			}
			env, err := loadEnv(g)
			if err != nil {
				return err
			}
			return tui.Run(env, tuiOpts(g, env), nil, env.Cfg == nil)
		},
	}
	root.PersistentFlags().BoolVar(&g.noColor, "no-color", false, "disable colors")
	root.PersistentFlags().BoolVar(&g.noAnim, "no-anim", false, "disable animations")
	root.PersistentFlags().BoolVar(&g.allowElevated, "allow-elevated", false, "allow running as root/Administrator (protections still apply)")

	root.AddCommand(setupCmd(g), scanCmd(g), cleanCmd(g), historyCmd(g), undoCmd(g), purgeCmd(g),
		rulesCmd(g), protectCmd(g), doctorCmd(g), configCmd(g), webCmd(g), versionCmd())
	return root
}

// ---------------------------------------------------------------- setup

func setupCmd(g *globals) *cobra.Command {
	var defaults bool
	cmd := &cobra.Command{
		Use:   "setup",
		Short: "Run the first-time setup wizard (or reconfigure)",
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := loadEnv(g)
			if err != nil {
				return err
			}
			if defaults {
				cfg := config.Default(env.Info)
				cfg.General.DefaultScope = "project"
				if err := env.Save(cfg); err != nil {
					return err
				}
				fmt.Println("Wrote default configuration to", env.CfgPath)
				return nil
			}
			if !interactive() {
				return fail(ExitUsage, "setup is interactive; use `smarttrash setup --defaults` in scripts")
			}
			return tui.Run(env, tuiOpts(g, env), nil, true)
		},
	}
	cmd.Flags().BoolVar(&defaults, "defaults", false, "write a safe default config without asking")
	return cmd
}

// ---------------------------------------------------------------- scan & clean

type scanFlags struct {
	scope      string
	deep       bool
	global     bool
	categories []string
	rules      []string
	minSize    string
	jsonOut    bool
	risk       string
	all        bool
}

func (f *scanFlags) bind(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.scope, "scope", "", "project | roots | home | system (default: from config; project when paths are given)")
	cmd.Flags().BoolVar(&f.deep, "deep", false, "deep scan: OS & app caches, high-storage folders, large files (whole system unless --scope is set)")
	cmd.Flags().BoolVar(&f.global, "global-caches", false, "also check global developer caches")
	cmd.Flags().StringSliceVar(&f.categories, "category", nil, "only these categories, e.g. javascript,python (see: smarttrash rules list)")
	cmd.Flags().StringSliceVar(&f.rules, "rule", nil, "only these rule ids")
	cmd.Flags().StringVar(&f.minSize, "min-size", "", "hide items smaller than this (e.g. 50MB)")
}

func (f *scanFlags) request(env *app.Env, args []string) (app.Request, error) {
	r := app.Request{Scope: f.scope, Paths: args, Deep: f.deep, GlobalCaches: f.global, Categories: f.categories, Only: f.rules, MinSize: -1}
	if r.Scope == "" {
		switch {
		case len(args) > 0:
			r.Scope = "project"
		case f.deep:
			r.Scope = "system"
		default:
			r.Scope = env.Config().General.DefaultScope
		}
	}
	if f.minSize != "" {
		v, err := config.ParseSize(f.minSize)
		if err != nil {
			return r, fail(ExitUsage, "--min-size: %v", err)
		}
		r.MinSize = v
	}
	return r, nil
}

func runScan(env *app.Env, req app.Request, progress bool) ([]*scanner.Candidate, *scanner.Summary, error) {
	opts, err := env.Options(req)
	if err != nil {
		if errors.Is(err, app.ErrConsent) {
			return nil, nil, fail(ExitSafety, "%v", err)
		}
		return nil, nil, fail(ExitUsage, "%v", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ch := make(chan scanner.Event, 256)
	go scanner.Run(ctx, opts, ch)
	var found []*scanner.Candidate
	var sum *scanner.Summary
	tty := progress && isatty.IsTerminal(os.Stderr.Fd())
	for ev := range ch {
		switch {
		case ev.Found != nil:
			found = append(found, ev.Found)
		case ev.Progress != nil && tty:
			p := ev.Progress
			fmt.Fprintf(os.Stderr, "\r\033[K%s… %s folders · %d items · %s", p.Phase, util.Count(p.Dirs), p.Found, util.Bytes(p.FoundBytes))
		case ev.Done != nil:
			sum = ev.Done
		}
	}
	if tty {
		fmt.Fprint(os.Stderr, "\r\033[K")
	}
	sort.Slice(found, func(i, j int) bool { return found[i].Reclaim > found[j].Reclaim })
	return found, sum, nil
}

func scanCmd(g *globals) *cobra.Command {
	f := &scanFlags{}
	cmd := &cobra.Command{
		Use:   "scan [PATH...]",
		Short: "Scan and report junk without deleting anything",
		Long:  "Scan and report. Nothing is ever deleted by this command.\nWith --json the output is machine-readable (schema smarttrash.scan/v1).",
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := loadEnv(g)
			if err != nil {
				return err
			}
			req, err := f.request(env, args)
			if err != nil {
				return err
			}
			found, sum, err := runScan(env, req, !f.jsonOut)
			if err != nil {
				return err
			}
			if f.jsonOut {
				return writeJSON(os.Stdout, env, req, found, sum)
			}
			printReport(os.Stdout, env, env.ScopeLabel(req), found, sum, g.noColor)
			return nil
		},
	}
	f.bind(cmd)
	cmd.Flags().BoolVar(&f.jsonOut, "json", false, "print JSON")
	return cmd
}

func cleanCmd(g *globals) *cobra.Command {
	f := &scanFlags{}
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "clean [PATH...]",
		Short: "Scan, choose what to remove, and clean (asks before every deletion)",
		Long: "Opens the interactive cleaner on a fresh scan. SmartTrash asks for your confirmation\n" +
			"before every deletion, so this command needs an interactive terminal.\n" +
			"Use --dry-run to only list what would be offered.",
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := loadEnv(g)
			if err != nil {
				return err
			}
			req, err := f.request(env, args)
			if err != nil {
				return err
			}
			if dryRun {
				found, sum, err := runScan(env, req, true)
				if err != nil {
					return err
				}
				printReport(os.Stdout, env, env.ScopeLabel(req)+" · dry run, nothing deleted", found, sum, g.noColor)
				return nil
			}
			if !interactive() {
				return fail(ExitSafety, "SmartTrash asks before every deletion, so cleaning needs an interactive terminal.\nUse `smarttrash clean --dry-run` or `smarttrash scan --json` in scripts.")
			}
			if env.Info.Mode != platform.ModeFull {
				return fail(ExitSafety, "cleaning is disabled: %s (scan still works)", env.Info.ModeReason)
			}
			if env.Cfg == nil {
				return tui.Run(env, tuiOpts(g, env), nil, true)
			}
			if _, err := env.Roots(req); err != nil {
				if errors.Is(err, app.ErrConsent) {
					return fail(ExitSafety, "%v", err)
				}
				return fail(ExitUsage, "%v", err)
			}
			return tui.Run(env, tuiOpts(g, env), &req, false)
		},
	}
	f.bind(cmd)
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "only list what would be offered; delete nothing")
	return cmd
}

// ---------------------------------------------------------------- report output

type jsonReport struct {
	Schema         string               `json:"schema"`
	ToolVersion    string               `json:"tool_version"`
	CatalogVersion string               `json:"catalog_version"`
	System         map[string]string    `json:"system"`
	Scope          string               `json:"scope"`
	Deep           bool                 `json:"deep"`
	DurationMS     int64                `json:"duration_ms"`
	Totals         map[string]int64     `json:"totals"`
	Errors         map[string]any       `json:"errors"`
	Items          []*scanner.Candidate `json:"items"`
}

func writeJSON(w io.Writer, env *app.Env, req app.Request, found []*scanner.Candidate, sum *scanner.Summary) error {
	var total, viewOnly int64
	n := int64(0)
	for _, c := range found {
		if c.ViewOnly {
			viewOnly += c.Reclaim
			continue
		}
		total += c.Reclaim
		n++
	}
	rep := jsonReport{
		Schema: "smarttrash.scan/v1", ToolVersion: app.Version, CatalogVersion: rules.CatalogVersion,
		System: map[string]string{"os": env.Info.OS, "name": env.Info.OSName, "version": env.Info.Version,
			"arch": env.Info.Arch, "distro": env.Info.Distro, "mode": env.Info.ModeName},
		Scope: req.Scope, Deep: req.Deep, Items: found,
		Totals: map[string]int64{"items": n, "reclaimable_bytes": total, "view_only_bytes": viewOnly},
		Errors: map[string]any{},
	}
	if sum != nil {
		rep.DurationMS = sum.Elapsed.Milliseconds()
		rep.Errors["unreadable_dirs"] = sum.Errors
		rep.Errors["root_errors"] = sum.RootErrors
		rep.Errors["skipped_by_safety"] = sum.Skipped
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}

func printReport(w io.Writer, env *app.Env, label string, found []*scanner.Candidate, sum *scanner.Summary, noColor bool) {
	c := newColors(!noColor && os.Getenv("NO_COLOR") == "" && isatty.IsTerminal(os.Stdout.Fd()))
	fmt.Fprintf(w, "%s %s\n", c.bold("SmartTrash"), c.dim("· "+label))
	if sum != nil {
		for _, e := range sum.RootErrors {
			fmt.Fprintln(w, c.red("  skipped root: ")+e)
		}
	}
	var total, viewOnly int64
	var n int
	for _, cand := range found {
		if cand.ViewOnly {
			continue
		}
		n++
		total += cand.Reclaim
		fmt.Fprintf(w, "  %s  %s  %-24s %s\n", c.risk(cand.RiskName, util.PadRight(cand.RiskName, 8)),
			util.PadLeft(util.Bytes(cand.Reclaim), 9), util.Truncate(cand.Name, 24), env.Info.Pretty(cand.Path))
	}
	first := true
	for _, cand := range found {
		if !cand.ViewOnly {
			continue
		}
		if first {
			fmt.Fprintln(w, c.dim("\n  High-storage folders (view only, never deleted by SmartTrash):"))
			first = false
		}
		viewOnly += cand.Reclaim
		advice := ""
		if cand.Rule != nil && cand.Rule.Advice != "" {
			advice = c.dim("  → " + cand.Rule.Advice)
		}
		fmt.Fprintf(w, "  %s  %s  %s%s\n", c.blue("view    "), util.PadLeft(util.Bytes(cand.Reclaim), 9), env.Info.Pretty(cand.Path), advice)
	}
	fmt.Fprintf(w, "\n  %s %s reclaimable in %d items", c.bold("Total:"), c.green(util.Bytes(total)), n)
	if viewOnly > 0 {
		fmt.Fprintf(w, c.dim(" · %s in view-only folders"), util.Bytes(viewOnly))
	}
	if sum != nil {
		fmt.Fprintf(w, c.dim(" · %s folders in %s"), util.Count(sum.Dirs), sum.Elapsed.Round(100*time.Millisecond))
		if sum.Errors > 0 {
			fmt.Fprintf(w, c.dim(" · %d unreadable"), sum.Errors)
		}
	}
	fmt.Fprintln(w)
	if n > 0 {
		fmt.Fprintln(w, c.dim("  Run `smarttrash` (or `smarttrash clean`) to choose what to remove; you'll be asked before each deletion."))
	}
}

// ---------------------------------------------------------------- history / undo / purge

func historyCmd(g *globals) *cobra.Command {
	return &cobra.Command{
		Use:   "history [SESSION]",
		Short: "List past clean sessions, or show one",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := loadEnv(g)
			if err != nil {
				return err
			}
			if len(args) == 1 {
				s, items, err := history.Load(env.StateDir, args[0])
				if err != nil {
					return fail(ExitUsage, "%v", err)
				}
				fmt.Printf("Session %s · %s · %s · %d removed (%s)\n", s.ID, s.Started.Local().Format("2006-01-02 15:04"), s.Mode, s.Done, util.Bytes(s.Bytes))
				for _, it := range items {
					state := it.Status
					if it.Restored {
						state = "restored"
					} else if it.Purged {
						state = "purged"
					}
					line := fmt.Sprintf("  %-10s %9s  %s", state, util.Bytes(it.Bytes), env.Info.Pretty(it.Path))
					if it.Reason != "" {
						line += "  (" + it.Reason + ")"
					}
					fmt.Println(line)
				}
				return nil
			}
			list, err := history.List(env.StateDir)
			if err != nil {
				return err
			}
			if len(list) == 0 {
				fmt.Println("No clean sessions yet.")
				return nil
			}
			for _, s := range list {
				extra := ""
				if s.Restored > 0 {
					extra += fmt.Sprintf(" · %d restored", s.Restored)
				}
				if s.Purged > 0 {
					extra += fmt.Sprintf(" · %d purged", s.Purged)
				}
				fmt.Printf("  %s  %s  %-9s %4d items  %9s%s\n", s.ID, s.Started.Local().Format("2006-01-02 15:04"), s.Mode, s.Done, util.Bytes(s.Bytes), extra)
			}
			return nil
		},
	}
}

func latestSession(env *app.Env, args []string) (string, error) {
	if len(args) == 1 {
		return args[0], nil
	}
	list, err := history.List(env.StateDir)
	if err != nil || len(list) == 0 {
		return "", fail(ExitUsage, "no clean sessions found")
	}
	return list[0].ID, nil
}

func ask(prompt, want string) bool {
	fmt.Print(prompt)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	line = strings.TrimSpace(line)
	if want == "" {
		return strings.EqualFold(line, "y") || strings.EqualFold(line, "yes")
	}
	return line == want
}

func undoCmd(g *globals) *cobra.Command {
	return &cobra.Command{
		Use:   "undo [SESSION]",
		Short: "Restore items a session moved to the Trash (default: latest session)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := loadEnv(g)
			if err != nil {
				return err
			}
			id, err := latestSession(env, args)
			if err != nil {
				return err
			}
			_, items, err := history.Load(env.StateDir, id)
			if err != nil {
				return fail(ExitUsage, "%v", err)
			}
			var todo []history.Item
			for _, it := range items {
				if it.Status == "done" && it.TrashPath != "" && !it.Restored && !it.Purged {
					todo = append(todo, it)
				}
			}
			if len(todo) == 0 {
				return fail(ExitUsage, "nothing to restore in session %s (permanent deletions cannot be undone)", id)
			}
			if !interactive() {
				return fail(ExitSafety, "undo asks for confirmation; run it in an interactive terminal")
			}
			fmt.Printf("Restore %d items from session %s back to where they were? [y/N] ", len(todo), id)
			if !ask("", "") {
				fmt.Println("Nothing restored.")
				return nil
			}
			cl := cleaner.New(env.Info, env.Guard(), cleaner.ModeTrash, nil)
			failed := 0
			for _, it := range todo {
				dest, err := cl.Restore(it.TrashPath, it.Path)
				if err != nil {
					failed++
					fmt.Printf("  ✗ %s: %v\n", env.Info.Pretty(it.Path), err)
					continue
				}
				_ = history.AppendTo(env.StateDir, id, history.Record{Type: "restored", Path: it.Path})
				fmt.Printf("  ✓ %s\n", env.Info.Pretty(dest))
			}
			if failed > 0 {
				return fail(ExitPartial, "%d items could not be restored", failed)
			}
			return nil
		},
	}
}

func purgeCmd(g *globals) *cobra.Command {
	var olderThan time.Duration
	cmd := &cobra.Command{
		Use:   "purge [SESSION]",
		Short: "Permanently free space held by items SmartTrash put in the Trash",
		Long: "Permanently deletes items that SmartTrash itself moved to the Trash (default: all sessions,\n" +
			"or only sessions older than --older-than). Other things in your Trash are never touched.\n" +
			"You are asked to confirm first.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := loadEnv(g)
			if err != nil {
				return err
			}
			var ids []string
			if len(args) == 1 {
				ids = []string{args[0]}
			} else {
				list, err := history.List(env.StateDir)
				if err != nil {
					return err
				}
				for _, s := range list {
					if olderThan == 0 || time.Since(s.Started) >= olderThan {
						ids = append(ids, s.ID)
					}
				}
			}
			type target struct {
				session string
				item    history.Item
			}
			var todo []target
			var bytes int64
			for _, id := range ids {
				_, items, err := history.Load(env.StateDir, id)
				if err != nil {
					continue
				}
				for _, it := range items {
					if it.Status == "done" && it.TrashPath != "" && !it.Restored && !it.Purged {
						if _, err := os.Lstat(it.TrashPath); err == nil {
							todo = append(todo, target{id, it})
							bytes += it.Bytes
						}
					}
				}
			}
			if len(todo) == 0 {
				fmt.Println("Nothing to purge.")
				return nil
			}
			if !interactive() {
				return fail(ExitSafety, "purge asks for confirmation; run it in an interactive terminal")
			}
			fmt.Printf("Permanently delete %d items (%s) that SmartTrash moved to the Trash? This cannot be undone.\n", len(todo), util.Bytes(bytes))
			if !ask(`Type "purge" to confirm: `, "purge") {
				fmt.Println("Nothing deleted.")
				return nil
			}
			cl := cleaner.New(env.Info, env.Guard(), cleaner.ModePermanent, nil)
			failed := 0
			for _, t := range todo {
				if err := cl.Purge(context.Background(), t.item.TrashPath); err != nil {
					failed++
					fmt.Printf("  ✗ %s: %v\n", filepath.Base(t.item.TrashPath), err)
					continue
				}
				_ = history.AppendTo(env.StateDir, t.session, history.Record{Type: "purged", Path: t.item.Path})
			}
			fmt.Printf("Freed about %s.\n", util.Bytes(bytes))
			if failed > 0 {
				return fail(ExitPartial, "%d items could not be purged", failed)
			}
			return nil
		},
	}
	cmd.Flags().DurationVar(&olderThan, "older-than", 0, "only sessions older than this (e.g. 168h)")
	return cmd
}

// ---------------------------------------------------------------- rules / protect

func rulesCmd(g *globals) *cobra.Command {
	cmd := &cobra.Command{Use: "rules", Short: "List junk rules, or test which rule matches a path"}
	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List built-in and custom rules",
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := loadEnv(g)
			if err != nil {
				return err
			}
			custom, _ := rules.BuildCustom(env.Config().Rules.Custom)
			enabled := map[string]bool{}
			for _, c := range env.Config().Categories.Enabled {
				enabled[c] = true
			}
			all := append(rules.Builtin(), custom...)
			for _, cat := range append(rules.Categories, rules.Category{ID: "custom", Name: "Custom rules"}) {
				var rs []*rules.Rule
				for _, r := range all {
					if r.Category == cat.ID {
						rs = append(rs, r)
					}
				}
				if len(rs) == 0 {
					continue
				}
				state := "off"
				if enabled[cat.ID] || cat.ID == "custom" {
					state = "on"
				}
				fmt.Printf("\n%s [%s] (%s)\n", cat.Name, cat.ID, state)
				for _, r := range rs {
					what := strings.Join(append(append([]string{}, r.Names...), r.Globs...), ", ")
					if what == "" {
						what = strings.Join(r.PathsFor(env.Info.OS), ", ")
					}
					if what == "" {
						continue
					}
					risk := r.Risk.String()
					if r.ViewOnly {
						risk = "view-only"
					}
					fmt.Printf("  %-22s %-9s %s\n", r.ID, risk, util.Truncate(what, 90))
				}
			}
			fmt.Printf("\nCatalog %s\n", rules.CatalogVersion)
			return nil
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "test PATH",
		Short: "Explain whether and why a path would be offered for cleaning",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := loadEnv(g)
			if err != nil {
				return err
			}
			p, _ := filepath.Abs(args[0])
			fi, err := os.Lstat(p)
			if err != nil {
				return fail(ExitUsage, "%v", err)
			}
			custom, _ := rules.BuildCustom(env.Config().Rules.Custom)
			sel := rules.Select(env.Info, rules.Selection{Custom: custom, Deep: true})
			m := rules.NewMatcher(env.Info.OS, sel)
			parent := filepath.Dir(p)
			names := rules.Names{}
			if list, err := os.ReadDir(parent); err == nil {
				for _, e := range list {
					names[e.Name()] = struct{}{}
				}
			}
			var r *rules.Rule
			var ev rules.Evidence
			var ok bool
			if fi.IsDir() {
				r, ev, ok = m.MatchDir(parent, names, filepath.Base(p))
			} else {
				r, ev, ok = m.MatchFile(parent, names, filepath.Base(p), fi, time.Now())
			}
			if !ok {
				fmt.Println("No rule matches", env.Info.Pretty(p))
				fmt.Println("(Global caches are matched by exact path; see `smarttrash rules list`.)")
			} else {
				fmt.Printf("Rule:     %s (%s, %s)\n", r.Name, r.ID, r.Risk)
				if ev.Marker != "" {
					fmt.Println("Marker:  ", env.Info.Pretty(ev.Marker))
				}
				if ev.Contains != "" {
					fmt.Println("Contains:", env.Info.Pretty(ev.Contains))
				}
				fmt.Println("Rebuild: ", r.Regenerate)
			}
			v := env.Guard().CheckDeletable(p)
			if v.Allowed {
				fmt.Println("Safety:   deletable (would still be confirmed with you first)")
			} else {
				fmt.Println("Safety:   PROTECTED:", v.Reason)
			}
			return nil
		},
	})
	return cmd
}

func protectCmd(g *globals) *cobra.Command {
	cmd := &cobra.Command{Use: "protect", Short: "Show or extend the folders SmartTrash will never touch"}
	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List protected paths for this OS",
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := loadEnv(g)
			if err != nil {
				return err
			}
			gd := env.Guard()
			fmt.Printf("Protection table for %s %s (%s)\n", env.Info.OSName, env.Info.Version, env.Info.Arch)
			for _, tier := range []safety.Tier{safety.Tier0, safety.Tier1, safety.Tier2} {
				title := map[safety.Tier]string{
					safety.Tier0: "Forbidden: never read, never deleted",
					safety.Tier1: "Restricted: not searched; only known caches inside may be removed",
					safety.Tier2: "Anchors: never deleted themselves; junk inside may be removed",
				}[tier]
				fmt.Printf("\n%s\n", title)
				for _, e := range gd.Entries() {
					if e.Tier == tier {
						tag := ""
						if e.User {
							tag = " [yours]"
						}
						fmt.Printf("  %-52s %s%s\n", env.Info.Pretty(e.Path), e.Reason, tag)
					}
				}
			}
			fmt.Println("\nProtected everywhere (by name):")
			for _, p := range gd.Patterns() {
				fmt.Printf("  %-28s %s\n", p.Path, p.Reason)
			}
			fmt.Println("\nAlso: every hidden folder directly in your home, every git repository, mount points,")
			fmt.Println("and anything shallower than", safety.MinDepth, "folders deep.")
			return nil
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "check PATH",
		Short: "Explain whether SmartTrash could ever delete PATH",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := loadEnv(g)
			if err != nil {
				return err
			}
			v := env.Guard().CheckDeletable(args[0])
			fmt.Println("Path:     ", v.Canonical)
			if v.Allowed {
				fmt.Println("Verdict:   not protected. It is only offered if a junk rule matches, and you confirm.")
				return nil
			}
			fmt.Println("Verdict:   PROTECTED")
			fmt.Println("Reason:   ", v.Reason)
			if v.Match != "" {
				fmt.Println("Rule:     ", v.Match, "("+v.Tier.String()+")")
			}
			return nil
		},
	})
	addRm := func(add bool) *cobra.Command {
		use, short := "add PATH", "Add a folder SmartTrash must never touch"
		if !add {
			use, short = "remove PATH", "Remove a folder you added (built-in protections cannot be removed)"
		}
		return &cobra.Command{
			Use: use, Short: short, Args: cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				env, err := loadEnv(g)
				if err != nil {
					return err
				}
				if env.Cfg == nil {
					return fail(ExitUsage, "run `smarttrash setup` first")
				}
				p, _ := filepath.Abs(args[0])
				cfg := env.Cfg
				var out []string
				found := false
				for _, x := range cfg.Protect.Paths {
					if env.Info.Expand(x) == p {
						found = true
						if !add {
							continue
						}
					}
					out = append(out, x)
				}
				if add && !found {
					out = append(out, p)
				}
				if !add && !found {
					return fail(ExitUsage, "%s is not in your protected list (built-in protections cannot be removed)", p)
				}
				cfg.Protect.Paths = out
				if err := env.Save(cfg); err != nil {
					return err
				}
				fmt.Println("Saved.")
				return nil
			},
		}
	}
	cmd.AddCommand(addRm(true), addRm(false))
	return cmd
}

// ---------------------------------------------------------------- doctor / config / version

func webCmd(g *globals) *cobra.Command {
	var port int
	var noOpen, noLogin bool
	cmd := &cobra.Command{
		Use:   "web",
		Short: "Open the web UI in your browser (local only)",
		Long: `Serve the web UI on 127.0.0.1 and open it in the default browser.

The server binds to the loopback interface only and prints a one-time link
containing a random session token; every API request must carry it.

The page then asks for the password of your account, which the operating
system verifies; SmartTrash never stores it. Items rated caution need the
password again, their typed name and a math answer before removal.
--no-login skips the sign-in (the link and those three checks still apply).

The same safety rules, confirmations and history apply as in the terminal
UI. Stop it with Ctrl+C.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if port < 0 || port > 65535 {
				return fail(ExitUsage, "--port must be between 0 and 65535")
			}
			env, err := loadEnv(g)
			if err != nil {
				return err
			}
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			err = web.Serve(ctx, env, web.Options{Port: port, Open: !noOpen, Out: os.Stdout, Login: !noLogin})
			if errors.Is(err, web.ErrNoAuth) {
				return fail(ExitError, "%v\nUse the terminal UI (smarttrash), or start the web UI without sign-in: smarttrash web --no-login", err)
			}
			return err
		},
	}
	cmd.Flags().IntVar(&port, "port", 0, "port to listen on (0 picks a free one)")
	cmd.Flags().BoolVar(&noOpen, "no-open", false, "print the link without opening a browser")
	cmd.Flags().BoolVar(&noLogin, "no-login", false, "skip the account-password sign-in (single-user machines)")
	return cmd
}

func doctorCmd(g *globals) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check permissions, configuration and environment",
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := app.Load()
			if env == nil {
				return err
			}
			c := newColors(!g.noColor && isatty.IsTerminal(os.Stdout.Fd()))
			ok := func(good bool, label, detail, fix string) {
				mark := c.green("✔")
				if !good {
					mark = c.yellow("!")
				}
				fmt.Printf("  %s %-18s %s\n", mark, label, detail)
				if !good && fix != "" {
					fmt.Printf("    %s\n", c.dim("→ "+fix))
				}
			}
			i := env.Info
			name := i.OSName + " " + i.Version
			if i.DistroName != "" {
				name = i.DistroName
			}
			ok(i.Mode == platform.ModeFull, "Operating system", name+" · "+i.Arch, "cleaning disabled: "+i.ModeReason)
			ok(!i.Elevated, "Privileges", map[bool]string{true: "elevated (root/Administrator)", false: "normal user"}[i.Elevated], "run SmartTrash as your normal user")
			ok(i.Home != "", "Home", i.Home, "")
			if err != nil {
				ok(false, "Config", err.Error(), "fix the file or run `smarttrash setup --reset`")
			} else if env.Cfg == nil {
				ok(false, "Config", "not set up yet", "run `smarttrash setup`")
			} else {
				ok(true, "Config", env.CfgPath, "")
			}
			ok(true, "History", env.StateDir, "")
			if i.FDA != nil {
				ok(*i.FDA, "Full Disk Access", map[bool]string{true: "granted", false: "not granted (some folders are skipped)"}[*i.FDA],
					"optional: System Settings › Privacy & Security › Full Disk Access › enable your terminal")
			}
			authErr := auth.Available()
			ok(authErr == nil, "Password check", map[bool]string{true: auth.Method() + " (web sign-in and high-risk items)", false: fmt.Sprint(authErr)}[authErr == nil],
				"the web UI needs --no-login here, and high-risk items can be removed only from the terminal UI")
			ok(i.GitPath != "", "git", map[bool]string{true: i.GitPath, false: "not found"}[i.GitPath != ""],
				"install git so SmartTrash can verify generic folders (build/, dist/) are not tracked")
			var vols []string
			for _, v := range i.Volumes {
				if v.Kind != platform.KindPseudo {
					vols = append(vols, fmt.Sprintf("%s (%s, %s)", v.Mount, v.FSType, v.Kind))
				}
			}
			ok(true, "Volumes", strings.Join(vols, ", "), "")
			if i.WSL {
				ok(true, "WSL", "detected: Windows drives under /mnt are skipped unless enabled", "")
			}
			if i.Container {
				ok(false, "Container", "running inside a container", "results only cover the container's filesystem")
			}
			gd := env.Guard()
			ok(true, "Protection", fmt.Sprintf("%d protected paths + %d protected names", len(gd.Entries()), len(gd.Patterns())), "")
			if env.Cfg != nil {
				ok(env.Cfg.Permissions.SystemScan, "Deep scan", map[bool]string{true: "permission granted " + env.Cfg.Permissions.SystemScanGrantedAt, false: "not permitted yet"}[env.Cfg.Permissions.SystemScan],
					"choose Deep scan in the app (or run setup) and type 'scan system'")
			}
			return nil
		},
	}
}

func configCmd(g *globals) *cobra.Command {
	cmd := &cobra.Command{Use: "config", Short: "Show the configuration file"}
	cmd.AddCommand(&cobra.Command{Use: "path", Short: "Print the config file path", RunE: func(cmd *cobra.Command, args []string) error {
		p, err := config.Path()
		if err != nil {
			return err
		}
		fmt.Println(p)
		return nil
	}})
	cmd.AddCommand(&cobra.Command{Use: "show", Short: "Print the config file", RunE: func(cmd *cobra.Command, args []string) error {
		p, err := config.Path()
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return fail(ExitUsage, "no config yet: run `smarttrash setup`")
		}
		os.Stdout.Write(b)
		return nil
	}})
	return cmd
}

func versionCmd() *cobra.Command {
	return &cobra.Command{Use: "version", Short: "Print version information", Run: func(cmd *cobra.Command, args []string) {
		info := platform.Detect()
		fmt.Printf("smarttrash %s (rules %s) · %s %s %s\n", app.Version, rules.CatalogVersion, info.OSName, info.Version, info.Arch)
		fmt.Printf("Built by %s · %s · %s\n", app.Author, app.Site, app.Repo)
	}}
}

// ---------------------------------------------------------------- colors

type colors struct{ on bool }

func newColors(on bool) colors { return colors{on: on} }

func (c colors) wrap(code, s string) string {
	if !c.on {
		return s
	}
	return "\033[" + code + "m" + s + "\033[0m"
}
func (c colors) bold(s string) string   { return c.wrap("1", s) }
func (c colors) dim(s string) string    { return c.wrap("2", s) }
func (c colors) red(s string) string    { return c.wrap("31", s) }
func (c colors) green(s string) string  { return c.wrap("32", s) }
func (c colors) yellow(s string) string { return c.wrap("33", s) }
func (c colors) blue(s string) string   { return c.wrap("34", s) }
func (c colors) risk(r, s string) string {
	switch r {
	case "safe":
		return c.green(s)
	case "moderate":
		return c.yellow(s)
	case "caution":
		return c.red(s)
	}
	return c.blue(s)
}
