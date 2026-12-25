// Package config loads and saves SmartTrash's TOML configuration.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	toml "github.com/pelletier/go-toml/v2"

	"github.com/avik-root/SmartTrash/internal/platform"
	"github.com/avik-root/SmartTrash/internal/rules"
)

// SchemaVersion is the current config schema.
const SchemaVersion = 1

// Config is the on-disk configuration.
type Config struct {
	Version     int         `toml:"version"`
	General     General     `toml:"general"`
	Scope       Scope       `toml:"scope"`
	Permissions Permissions `toml:"permissions"`
	Categories  Categories  `toml:"categories"`
	Rules       Rules       `toml:"rules"`
	Protect     Protect     `toml:"protect"`
}

type General struct {
	DefaultScope string `toml:"default_scope" comment:"project | roots | home | system"`
	DeleteMode   string `toml:"delete_mode" comment:"trash (recoverable) | permanent"`
	ConfirmEach  bool   `toml:"confirm_each" comment:"ask before every single item (true) or once per batch (false)"`
	StaleDays    int    `toml:"stale_days" comment:"projects active within this many days are not pre-selected"`
	MinSize      string `toml:"min_size" comment:"hide items smaller than this"`
	Animations   bool   `toml:"animations"`
	Workers      int    `toml:"workers" comment:"0 = automatic"`
	HistoryDays  int    `toml:"history_days"`
}

type Scope struct {
	Roots              []string `toml:"roots"`
	Exclude            []string `toml:"exclude"`
	IncludeRemovable   bool     `toml:"include_removable"`
	IncludeNetwork     bool     `toml:"include_network"`
	IncludeCloudSynced bool     `toml:"include_cloud_synced"`
	LargeFolderSize    string   `toml:"large_folder_size" comment:"deep scan: report folders at least this big"`
	LargeFileSize      string   `toml:"large_file_size" comment:"deep scan: report files at least this big"`
}

type Permissions struct {
	SystemScan          bool   `toml:"system_scan" comment:"granted in setup by typing 'scan system'"`
	SystemScanGrantedAt string `toml:"system_scan_granted_at"`
}

type Categories struct {
	Enabled []string `toml:"enabled"`
}

type Rules struct {
	Disabled []string           `toml:"disabled"`
	Custom   []rules.CustomSpec `toml:"custom"`
}

type Protect struct {
	Paths []string `toml:"paths" comment:"extra folders SmartTrash must never touch"`
}

// Default returns a safe default configuration for the detected system.
func Default(info platform.Info) *Config {
	return &Config{
		Version: SchemaVersion,
		General: General{
			DefaultScope: "roots", DeleteMode: "trash", ConfirmEach: true, StaleDays: 14,
			MinSize: "1MB", Animations: true, HistoryDays: 90,
		},
		Scope:      Scope{LargeFolderSize: "500MB", LargeFileSize: "1GB", Exclude: []string{}},
		Categories: Categories{Enabled: rules.DefaultCategories(info.Toolchains)},
		Rules:      Rules{Disabled: []string{}},
		Protect:    Protect{Paths: []string{}},
	}
}

// Dir is the configuration directory.
func Dir() (string, error) {
	if p := os.Getenv("SMARTTRASH_CONFIG"); p != "" {
		return filepath.Dir(p), nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "smarttrash"), nil
}

// Path is the configuration file path (override with SMARTTRASH_CONFIG).
func Path() (string, error) {
	if p := os.Getenv("SMARTTRASH_CONFIG"); p != "" {
		return p, nil
	}
	d, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "config.toml"), nil
}

// StateDir holds journals and logs.
func StateDir() (string, error) {
	if p := os.Getenv("SMARTTRASH_STATE"); p != "" {
		return p, nil
	}
	switch runtime.GOOS {
	case "windows":
		if d := os.Getenv("LOCALAPPDATA"); d != "" {
			return filepath.Join(d, "smarttrash"), nil
		}
	case "darwin":
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, "Library", "Application Support", "smarttrash", "state"), nil
		}
	default:
		if d := os.Getenv("XDG_STATE_HOME"); d != "" {
			return filepath.Join(d, "smarttrash"), nil
		}
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, ".local", "state", "smarttrash"), nil
		}
	}
	return "", errors.New("cannot determine state directory")
}

// ErrNotFound means setup has not been run.
var ErrNotFound = errors.New("no configuration found")

// Load reads the config at path.
func Load(path string, info platform.Info) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	cfg := Default(info)
	dec := toml.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(cfg); err != nil {
		var de *toml.DecodeError
		if errors.As(err, &de) {
			row, col := de.Position()
			return nil, fmt.Errorf("%s:%d:%d: %s", path, row, col, de.Error())
		}
		var sm *toml.StrictMissingError
		if errors.As(err, &sm) {
			return nil, fmt.Errorf("%s: unknown setting: %s", path, sm.String())
		}
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if cfg.Version > SchemaVersion {
		return nil, fmt.Errorf("%s: config version %d is newer than this SmartTrash supports (%d)", path, cfg.Version, SchemaVersion)
	}
	cfg.Version = SchemaVersion
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, nil
}

// Validate checks values.
func (c *Config) Validate() error {
	switch c.General.DefaultScope {
	case "project", "roots", "home", "system":
	default:
		return fmt.Errorf("general.default_scope: %q is not one of project, roots, home, system", c.General.DefaultScope)
	}
	switch c.General.DeleteMode {
	case "trash", "permanent":
	default:
		return fmt.Errorf("general.delete_mode: %q is not trash or permanent", c.General.DeleteMode)
	}
	for _, s := range []struct{ k, v string }{{"general.min_size", c.General.MinSize},
		{"scope.large_folder_size", c.Scope.LargeFolderSize}, {"scope.large_file_size", c.Scope.LargeFileSize}} {
		if _, err := ParseSize(s.v); err != nil {
			return fmt.Errorf("%s: %v", s.k, err)
		}
	}
	if _, err := rules.BuildCustom(c.Rules.Custom); err != nil {
		return err
	}
	return nil
}

// Save writes the config atomically with owner-only permissions.
func Save(path string, c *Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := toml.Marshal(c)
	if err != nil {
		return err
	}
	header := "# SmartTrash configuration. Re-run `smarttrash setup` to change it interactively.\n" +
		"# Built-in protections cannot be removed here; [protect] can only add more.\n\n"
	tmp, err := os.CreateTemp(filepath.Dir(path), ".config-*.toml")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(header + string(data)); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o600); err != nil && runtime.GOOS != "windows" {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// GrantSystemScan records consent for whole-system scanning.
func (c *Config) GrantSystemScan() {
	c.Permissions.SystemScan = true
	c.Permissions.SystemScanGrantedAt = time.Now().UTC().Format(time.RFC3339)
}

// ParseSize parses sizes like 500MB, 1.5GB, 0.
func ParseSize(s string) (int64, error) {
	s = strings.TrimSpace(strings.ToUpper(s))
	if s == "" || s == "0" {
		return 0, nil
	}
	mult := int64(1)
	for _, u := range []struct {
		suf string
		m   int64
	}{{"TB", 1 << 40}, {"GB", 1 << 30}, {"MB", 1 << 20}, {"KB", 1 << 10}, {"T", 1 << 40}, {"G", 1 << 30}, {"M", 1 << 20}, {"K", 1 << 10}, {"B", 1}} {
		if strings.HasSuffix(s, u.suf) {
			mult = u.m
			s = strings.TrimSpace(strings.TrimSuffix(s, u.suf))
			break
		}
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || f < 0 {
		return 0, fmt.Errorf("invalid size %q (examples: 500MB, 1GB)", s)
	}
	return int64(f * float64(mult)), nil
}

// MustSize parses a size, returning def on error.
func MustSize(s string, def int64) int64 {
	v, err := ParseSize(s)
	if err != nil {
		return def
	}
	return v
}
