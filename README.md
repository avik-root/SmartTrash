# SmartTrash

A safety-first disk cleaner for developer machines: a terminal UI, a local web UI and a scriptable CLI. It is a single Go binary for macOS, Linux and Windows.

SmartTrash finds disk usage that can be regenerated, such as dependency folders, build outputs, virtual environments, toolchain caches, and OS and browser caches. It shows what each item is, why it matched and how to rebuild it. Nothing is removed until you confirm, and by default removal goes to the system Trash, so it can be undone.

```
 SmartTrash › Results                                            97 items · 31.2 GB
 ▾ [■] ~/code/shop-api (3)                         2.4 GB ██████████████   3mo ago
       [✓] dist                  JavaScript  safe     310 MB ██▏
       [ ] node_modules          JavaScript  moderate 1.9 GB ████████████▉
 ▾ [✓] Developer caches (6)                       14.1 GB █████████████▉
       [✓] ~/.npm/_cacache       Cache       safe    11.7 GB ███████████▋
 ▾ [-] High-storage folders (view only) (12)       74.1 GB
       [-] ~/Library/Developer/CoreSimulator/Devices  view-only  11.2 GB
 Selected 41 · 22.9 GB   space select · / filter · s sort · tab group · enter clean
```

**Design principles**

- **Fail closed.** The OS is identified before anything else. Protected system paths are compiled in. On a system SmartTrash cannot verify, it runs read-only.
- **Allowlist, not denylist.** Only folders matched by a rule with on-disk evidence are offered. For example, `node_modules` must have a `package.json` next to it.
- **Explicit consent.** Every removal is confirmed. Scanning the whole system requires a one-time typed grant.
- **Reversible by default.** Removal goes to the Trash or Recycle Bin, and each session is journaled so it can be undone or purged.
- **Self-contained.** Static binary, no CGO, no network access, no telemetry.

## Contents

- [Installation](#installation)
- [Usage](#usage)
- [Detection](#detection)
- [Safety model](#safety-model)
- [Architecture](#architecture)
- [Configuration](#configuration)
- [Development](#development)
- [Troubleshooting](#troubleshooting)
- [License](#license)

## Installation

Building from source requires Go (version per `go.mod`).

```sh
git clone https://github.com/avik-root/SmartTrash.git
cd SmartTrash
go build -o smarttrash ./cmd/smarttrash
./smarttrash version
```

To run `smarttrash` from any directory, install it into a directory on your `PATH`:

```sh
go build -o ~/.local/bin/smarttrash ./cmd/smarttrash     # if ~/.local/bin is on PATH
# or
go install ./cmd/smarttrash                              # installs to $(go env GOPATH)/bin
```

To set the version string at build time:

```sh
go build -ldflags "-X github.com/avik-root/SmartTrash/internal/app.Version=1.0.0" -o smarttrash ./cmd/smarttrash
```

It cross-compiles with no extra toolchain:

```sh
for os in darwin linux windows; do for arch in amd64 arm64; do
  GOOS=$os GOARCH=$arch CGO_ENABLED=0 go build -o dist/smarttrash-$os-$arch ./cmd/smarttrash
done; done
```

The binary does not update itself, so rebuild after pulling changes.

## Usage

### Interactive terminal UI

```sh
smarttrash
```

The first run opens a short setup wizard. It shows the detected system, loads the protection tables for the OS, picks the default scan scope (workspace folders are discovered automatically), and optionally grants whole-system scanning. It also sets the removal preferences. Later runs open straight to the dashboard.

Results keys: `↑↓` move · `space` toggle item or group · `←→` collapse or expand · `a` / `n` / `i` select all, none or invert · `A` safe only · `/` filter · `s` sort · `tab` group by project or ecosystem · `d` details · `o` reveal in file manager · `x` always exclude · `r` rescan · `enter` review and clean · `?` help.

At the confirmation step, each item gets its own prompt: `y` remove · `n` skip · `a` yes to all remaining · `q` stop. Items rated *caution* are always prompted individually.

### Web UI

```sh
smarttrash web                         # serves on 127.0.0.1 and opens the browser
smarttrash web --port 8080 --no-open
```

The web UI offers the same workflow with visual exploration:
- a squarified treemap of reclaimable space
- a per-ecosystem breakdown
- a filterable, grouped result list with a details panel
- the per-item confirmation flow
- history with undo and purge
- the full settings editor

It uses the same configuration, rules, safety guard and journal as the terminal UI.

The server is meant to be safe on a shared machine:

| Control | Detail |
|---|---|
| Loopback only | Binds to `127.0.0.1` and never to other interfaces. |
| Session token | 256-bit random token per run, delivered in the URL fragment (which browsers do not send to the server), required as a header on every API call, and compared in constant time. |
| DNS rebinding | Requests whose `Host` is not `127.0.0.1:<port>` or `localhost:<port>` are rejected. |
| CSRF | State-changing requests require a same-origin `Origin` and `Content-Type: application/json`. Bodies are capped at 1 MB. |
| Content Security Policy | `default-src 'none'`, scripts and styles from self only, no inline code, `frame-ancestors 'none'`. |
| Rendering | All file names are rendered as text nodes, never as HTML. |
| Assets | Embedded in the binary with `go:embed`. No CDN or external requests. |

Typed confirmations are enforced by the server, not only by the page:
- deep-scan consent requires `scan system`
- permanent deletion requires `delete`
- purge requires `purge`

### Scripting

Commands that can delete need an interactive terminal. In scripts, use the read-only commands:

```sh
smarttrash scan ~/code --json            # schema: smarttrash.scan/v1
smarttrash clean ~/code --dry-run        # what would be offered; deletes nothing
smarttrash protect check /some/path      # explain whether a path is protected and why
```

`smarttrash clean` without a TTY exits with code `4`.

| Exit code | Meaning |
|---|---|
| `0` | Success |
| `1` | Error |
| `2` | Usage or configuration error |
| `3` | Partial failure (some items failed) |
| `4` | Safety refusal (no TTY for a deleting command, missing consent, running as root) |

### Command reference

| Command | Description |
|---|---|
| `smarttrash` | Terminal UI (setup wizard on first run) |
| `smarttrash web [--port N] [--no-open]` | Local web UI |
| `smarttrash setup [--defaults]` | Re-run the setup wizard |
| `smarttrash scan [PATH] [--scope project\|roots\|home\|system] [--deep] [--json]` | Scan and report; never deletes |
| `smarttrash clean [PATH] [--dry-run]` | Interactive clean with per-item confirmation |
| `smarttrash history` | List past sessions |
| `smarttrash undo [SESSION]` | Restore a session from the Trash (macOS, Linux) |
| `smarttrash purge [--older-than 720h]` | Permanently delete only items SmartTrash moved to the Trash |
| `smarttrash rules list` / `rules test PATH` | Inspect the rule catalog, or test which rule matches a path |
| `smarttrash protect list\|check\|add\|remove` | Inspect or extend the protected paths |
| `smarttrash doctor` | Environment, permission and configuration checks |
| `smarttrash config path\|show` | Locate or print the configuration |
| `smarttrash version` | Version and rule catalog version |

Global flags: `--no-color`, `--no-anim`, `--allow-elevated`. SmartTrash refuses to run as root or Administrator unless `--allow-elevated` is passed, and it never needs elevation.

## Detection

| Group | Examples | Action |
|---|---|---|
| Project artifacts | `node_modules`, `.next`, `dist` (git-ignored), `.venv`, `__pycache__`, `target/`, `build/`, `obj/`, `.gradle`, `Pods`, `.dart_tool`, `zig-cache`, `.terraform`, Unity `Library/`: about 45 rules across 20+ ecosystems | Removable after confirmation |
| Developer caches | npm, yarn, pnpm, bun, pip, uv, Poetry, conda, Cargo, Go build and module cache, Gradle, Maven, NuGet, Composer, CocoaPods, Homebrew, Xcode DerivedData and DeviceSupport, Playwright, Hugging Face | Removable after confirmation |
| System and app caches (deep scan) | `~/Library/Caches/*`, `~/.cache/*`, `%TEMP%` entries older than 7 days, browser caches, crash reports, logs | Removable after confirmation |
| Clutter | `.DS_Store`, `Thumbs.db`, `npm-debug.log`, old installers in Downloads (caution) | Removable after confirmation |
| High-storage (deep scan) | Folders of 500 MB or more, files of 1 GB or more, simulators, iOS backups, Docker data, large app data | View only, with advice |

Rules are evidence-based. `target/` requires `Cargo.toml` or `pom.xml`, and a virtualenv must contain `pyvenv.cfg`. Generic names such as `build/` and `dist/` must be git-ignored or untracked, or they are raised to *caution*. Each item carries a risk level:
- **safe**: regenerated automatically
- **moderate**: needs a reinstall or rebuild; not preselected in projects active within `stale_days`
- **caution**: expensive or impossible to regenerate; never preselected, always confirmed on its own

## Safety model

Protection is layered. An item must pass every layer, both when it is discovered and again immediately before it is removed.

1. **Platform identification.** OS, version, architecture, volumes and mount points are detected first. If the system cannot be verified, SmartTrash runs read-only: scanning works and removal is disabled.
2. **Compiled-in protected paths**, in three tiers:
   - *Forbidden*: never read or deleted, for example `/`, `/System`, `/usr`, `C:\Windows`, `Program Files`, `~/.ssh` and cloud-synced folders.
   - *Restricted*: only exact allowlisted caches inside may be removed, for example `~/Library`, `AppData` and `/tmp`.
   - *Anchors*: never deleted themselves, for example home, Desktop and Documents.

   User configuration can add protected paths but cannot remove built-in ones (`smarttrash protect list`).
3. **Structural rules.**
   - Mount points, drive roots, hidden folders directly under home, and anything fewer than three levels deep are never deletable.
   - Version-control directories (`.git`, `.hg`, `.svn`, …) are protected everywhere.
   - A candidate that contains a repository is never offered, and the permanent remover refuses to delete one.
4. **Evidence and git state.** A rule matches only if its marker files exist. Generic candidates are checked with `git ls-files`, so tracked files are never offered.
5. **Per-folder opt-out.** A `.smarttrashkeep` file excludes its folder and everything inside it.
6. **Consent.** Whole-system scanning requires typing `scan system` once. This also applies to choosing `/`, a drive root, a mount point or a parent of the home folder as a "project" or workspace folder. Every removal is confirmed. Batch mode asks once per batch, and requires typing `delete` for permanent mode or for selections of 10 GB or more.
7. **Revalidation before removal.** Immediately before each item is removed, the guard runs again. The path must not have become a symlink, it must be the same filesystem object (inode or file ID), and its markers and rule must still hold. Anything that changed is skipped and reported.
8. **Reversible removal and journal.** Items are moved to the native Trash:
   - macOS: `~/.Trash` or the per-volume `.Trashes`, by rename
   - Linux: FreeDesktop.org trash specification
   - Windows: Recycle Bin, via the shell

   An append-only JSONL journal is written before and after each operation, so `undo` and `purge` stay accurate even after a crash. The permanent remover never follows symlinks or crosses filesystems.

## Architecture

```
cmd/smarttrash ──> internal/cli ──┬──> internal/tui   (Bubble Tea terminal UI)
                                  └──> internal/web   (net/http + embedded static UI)
                                            │
                     internal/app (Env: config + platform + guard + rules)
                                            │
     platform ──> safety ──> rules ──> scanner ──> candidates ──> cleaner ──> history
```

| Package | Responsibility |
|---|---|
| `internal/platform` | OS, version, volume and directory detection; read-only mode decision |
| `internal/safety` | The guard: protected-path tables per OS, path canonicalization, `CheckScannable` and `CheckDeletable` |
| `internal/rules` | Rule catalog, marker and evidence matching, risk levels, custom-rule validation |
| `internal/scanner` | Concurrent filesystem walker, size accounting (hard-link and overlap aware), deep-scan aggregation |
| `internal/gitinfo` | Git ignore and tracked state, and project activity, for candidates |
| `internal/cleaner` | Revalidation, Trash backends per OS, safe permanent remover |
| `internal/history` | Append-only session journal; undo and purge bookkeeping |
| `internal/ops` | Restore, purge and reveal operations shared by the UIs |
| `internal/config` | TOML configuration, defaults, validation, file locations |
| `internal/app` | Wires the above into an `Env`; resolves scan scopes and enforces consent |
| `internal/cli` | Cobra command tree and exit codes |
| `internal/tui` | Terminal UI (Bubble Tea, Lip Gloss) |
| `internal/web` | Local HTTP server, JSON API, embedded HTML, CSS and JS (no build step, no frameworks) |
| `internal/termbg` | Bounded terminal background detection that runs before the UI libraries initialize, to avoid startup stalls on silent terminals |

The web UI uses the same core packages as the terminal UI. Scan results are streamed incrementally (`GET /api/scan?since=N`), and cleanups run one item per request (`POST /api/clean/item`), so each confirmation maps to exactly one server-side removal.

## Configuration

The configuration file is TOML:

| OS | Location |
|---|---|
| macOS | `~/Library/Application Support/smarttrash/config.toml` |
| Linux | `$XDG_CONFIG_HOME/smarttrash/config.toml` (default `~/.config/smarttrash/`) |
| Windows | `%APPDATA%\smarttrash\config.toml` |

`smarttrash config path` prints the resolved path. Two environment variables override the locations: `SMARTTRASH_CONFIG` for the config file and `SMARTTRASH_STATE` for the history and state directory. They are useful for tests and for isolated profiles.

| Key | Default | Description |
|---|---|---|
| `general.default_scope` | `roots` | `project`, `roots`, `home` or `system` |
| `general.delete_mode` | `trash` | `trash` or `permanent` |
| `general.confirm_each` | `true` | Confirm every item (`true`) or once per batch |
| `general.stale_days` | `14` | Projects active within this window are not preselected |
| `general.min_size` | `1MB` | Hide smaller items |
| `general.history_days` | `90` | Journal retention |
| `scope.roots` | chosen in setup | Workspace folders |
| `scope.exclude` | `[]` | Paths never shown |
| `scope.large_folder_size` / `large_file_size` | `500MB` / `1GB` | Deep-scan reporting thresholds |
| `scope.include_removable` | `false` | Include removable drives in system scans |
| `permissions.system_scan` | `false` | Set by typing `scan system` in setup or the web UI |
| `categories.enabled` | all | Ecosystems to scan |
| `rules.disabled` | `[]` | Rule IDs to turn off |
| `protect.paths` | `[]` | Additional protected folders |

Custom rules are validated strictly:
- single folder names only: no paths, and no wildcards that match almost everything
- no protected names
- a rule without marker files is always *caution*

```toml
[[rules.custom]]
id = "elm"
names = ["elm-stuff"]
markers_any = ["elm.json"]
risk = "safe"
regenerate = "elm make"
```

## Development

```sh
go build ./...
go test ./...                                          # unit and integration tests
go test -race ./internal/scanner/ ./internal/cleaner/ ./internal/web/
go test -run='^$' -fuzz=FuzzCheckDeletable ./internal/safety/
GOOS=windows go vet ./... && GOOS=linux go vet ./...   # cross-platform checks
gofmt -l .
```

Conventions:

- **Fixtures.** Tests create fixtures under the package directory (`testtmp-*`, git-ignored) via `internal/testutil`, not in the system temp folder. On macOS the system temp folder is under `/private`, which the guard deliberately refuses to touch. Tests that need configuration set `SMARTTRASH_CONFIG` and `SMARTTRASH_STATE` to temporary paths, and must never use the developer's real profile.
- **Adding a rule.** Add an entry to `internal/rules/catalog.go` with marker files, a risk level and a `regenerate` hint. `internal/rules/rules_test.go` checks that the catalog is well-formed and that directory rules require evidence.
- **Changing the guard.** Extend the OS tables in `internal/safety/tables.go` and add cases to `guard_test.go`. Any change that could widen what is deletable needs a test that it does not.
- **Web assets.** These are plain files in `internal/web/static`, embedded at build time. Do not add inline scripts or styles, which the CSP blocks, and never build DOM from data with `innerHTML`.
- **No emoji in UI text.** Use text labels and the existing line icons.

The product requirements and design rationale are in [PRD.md](PRD.md).

## Troubleshooting

| Symptom | Resolution |
|---|---|
| `command not found: smarttrash` | The binary is not on `PATH`. Run `./smarttrash` from the repository or install it as shown above; check with `which smarttrash`. |
| Blank screen at startup | SmartTrash queries the terminal background color with a 600 ms limit. If the screen stays blank, run with `--no-anim` and report your terminal and `$TERM`. |
| "Please enlarge the terminal" | The terminal UI needs at least 60×18 cells. |
| Web UI shows "Open SmartTrash from your terminal" | The page needs the tokenized link printed by `smarttrash web`. Each run issues a new link. |
| Deep scan finds little on macOS | Grant Full Disk Access to your terminal (System Settings › Privacy & Security). `smarttrash doctor` reports the current state. |

## License

MIT. See [LICENSE](LICENSE).
