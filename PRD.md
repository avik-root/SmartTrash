# SmartTrash: Product Requirements Document

| Field        | Value                                                     |
|--------------|-----------------------------------------------------------|
| Product      | **SmartTrash** (binary: `smarttrash`)                     |
| Type         | Cross-platform, interactive CLI/TUI junk cleaner for developers |
| Language     | Go (single static binary, no CGO)                         |
| Platforms    | macOS, Linux, Windows (amd64 + arm64)                     |
| License      | MIT                                                       |
| Status       | v1.4: implemented (see §0, Revision 1.1, rows R11–R19)    |
| Last updated | 2026-12-26                                                |

---

## 0. Revision 1.1 (decisions made during the build)

These decisions override anything below that contradicts them.

| # | Change | Where |
|---|--------|-------|
| R1 | **Always ask before deleting.** Default `confirm_each = true`: every item gets its own *Remove? y / n / a / q* card. `a` (yes to all) never covers **caution** items, which are always confirmed one by one. In batch mode (`confirm_each = false`) there is one confirmation for the batch, which must be **typed** (`delete`) for permanent mode or ≥ 10 GB. | FR-CLEAN-01 |
| R2 | **Non-interactive mode can never delete.** `--yes` does not exist. `smarttrash clean` without a TTY exits with code 4; scripts use `clean --dry-run` or `scan --json`. Undo and purge also ask (`y/N`, typed `purge`). | FR-CLI-02, FR-CLEAN-11 |
| R3 | **Deep scan.** A new scan mode (whole system with consent, or `--deep` on any scope) adds OS & app caches, browser caches, temp files older than 7 days, crash reports and logs, and a **high-storage report** (large folders ≥ 500 MB and files ≥ 1 GB). | §7.14 |
| R4 | **High-storage and system-managed items are view-only.** They are shown with size and advice (e.g. `xcrun simctl delete unavailable`, `docker system prune`), never selected, never deleted. View-only sizes exclude anything listed elsewhere, so totals are never double counted. | §7.14 |
| R5 | **Animated TUI.** Gradient shimmer logo, spinners, comet progress bar, tweened counters, growing size bars, pulsing cursor and borders, slide-in finds, typewriter log, count-up summary with sparkles. Disabled with `--no-anim`, `animations = false`, `NO_COLOR` or a dumb terminal. | §7.15 |
| R6 | **All categories enabled by default.** Detection depends on marker files rather than installed toolchains; the wizard shows which ecosystems were detected. | §7.2 |
| R7 | **Hidden folders directly under home are always restricted** (e.g. `~/.npm` is never deleted whole; only known caches inside it, such as `~/.npm/_cacache`, are offered). | §7.3 |
| R8 | **Repositories and keep markers are absolute.** A candidate that contains `.git`/`.hg`/`.svn` or a `.smarttrashkeep` file anywhere inside is never offered; the cleaner re-checks for the keep marker before each item and the permanent remover refuses to delete a version-control folder. | FR-CLEAN-05 |
| R9 | **Global install prefixes are skipped.** An unmatched `node_modules`, `site-packages` or `dist-packages` (e.g. inside a Node or Python installation) is never entered or offered. | §7.5 |
| R10 | **Old installers in Downloads** (`.dmg`, `.pkg`, `.iso`, `.msi`, `.msix`, `.appx`, `.deb`, `.rpm` untouched for 30+ days) are offered as **caution** items. | §7.6.3 |
| R11 | **Local web UI** (`smarttrash web`): the same workflow in a browser, with a treemap, per-item confirmation, history and settings. It is served on loopback only, behind a per-run session token. | §7.16 |
| R12 | **Wide folders need consent.** Choosing `/`, a drive root, a mount point or a parent of the home folder (e.g. `/Users`, `C:\Users`) as a project or workspace folder counts as a whole-system scan and requires the `scan system` grant, in every interface. | FR-SCOPE-02 |
| R13 | **No emoji in the interface.** Status is conveyed with text labels, colour and line icons. | §7.8, §7.16 |
| R14 | **Web sign-in with the account password.** `smarttrash web` asks for the password of the account that started it before showing anything. The OS verifies it (macOS Directory Services, Linux `unix_chkpwd`, Windows `LogonUser`); it is never stored. Sessions expire after 30 minutes idle or 12 hours. Five wrong passwords pause sign-in for 30 s, doubling to 15 min. `--no-login` turns sign-in off; if passwords cannot be verified, the server refuses to start without it. | FR-WEB-09 |
| R15 | **Three checks for caution items.** Before a caution item is removed: (1) the account password, (2) the item's exact name, (3) a short arithmetic question. In the web UI the server enforces all three with a single-use, 5-minute challenge per item, even with `--no-login`. The terminal UI runs the same checks, allows three attempts per check and then skips the item; where passwords cannot be verified it asks for the name and the math check. | FR-WEB-10, §7.9 |
| R16 | **Advanced web UI.** Sidebar layout, command palette (`⌘K`/`Ctrl K`), keyboard shortcuts, light/dark/system theme, an overview of free space per drive, a live scan view, a zoomable treemap with breakdowns by ecosystem, age and risk, CSV/JSON export and a history chart. | FR-WEB-01, FR-WEB-07, FR-WEB-11 |
| R17 | **Developer credit and website.** SmartTrash is built by **itsavik** ([itsavik.com](https://itsavik.com)); the credit appears in `smarttrash version` and `--help`, the TUI dashboard and help, and the web UI sidebar, sign-in screen and About panel. The product website and documentation live in `website/` (React, Vite and Motion, prerendered to static HTML, deployable to Vercel). | §7.16, FR-WEB-12 |
| R18 | **Brand mark.** The logo is a bin of three layers with the middle one pulled out (SmartTrash takes out only the layer that is safe to remove). It is a transparent SVG whose colours follow the light or dark theme: the favicon uses a `prefers-color-scheme` query, and the web UI draws it inline with theme tokens. The website, the web UI, the README art and the app icons share one geometry. | FR-WEB-07, §7.16 |
| R19 | **Website: OS-aware, legal pages, SEO.** The site detects the visitor's OS (macOS, Linux or Windows) before the first paint and shows matching install commands, keyboard hints and wording (Recycle Bin on Windows); a choice made with the OS switcher is remembered in local storage. It has a Privacy Policy (`/privacy`) and Terms and Conditions (`/terms`) that match the software's behaviour (no network access, local-only data). Every page has its own title, description, canonical URL, Open Graph and Twitter tags and JSON-LD, and the build writes `sitemap.xml`, `robots.txt` and a web manifest. | §7.16 |

---

## Table of Contents

0. [Revision 1.1](#0-revision-11-decisions-made-during-the-build)
1. [Summary](#1-summary)
2. [Problem Statement](#2-problem-statement)
3. [Goals and Non-Goals](#3-goals-and-non-goals)
4. [Target Users](#4-target-users)
5. [User Stories](#5-user-stories)
6. [Safety Principles](#6-safety-principles)
7. [Functional Requirements](#7-functional-requirements)
   - 7.1 [Platform Detection](#71-platform-detection)
   - 7.2 [First-Run Setup Wizard](#72-first-run-setup-wizard)
   - 7.3 [Safety & Protection Layer](#73-safety--protection-layer)
   - 7.4 [Scan Scopes & Permissions](#74-scan-scopes--permissions)
   - 7.5 [Junk Detection Engine](#75-junk-detection-engine)
   - 7.6 [Built-in Junk Catalog](#76-built-in-junk-catalog)
   - 7.7 [Scanner](#77-scanner)
   - 7.8 [Interactive TUI](#78-interactive-tui)
   - 7.9 [Cleaning](#79-cleaning)
   - 7.10 [History, Undo & Purge](#710-history-undo--purge)
   - 7.11 [Configuration](#711-configuration)
   - 7.12 [Command-Line Interface](#712-command-line-interface)
   - 7.13 [Reporting](#713-reporting)
   - 7.14 [Deep Scan](#714-deep-scan)
   - 7.15 [Animated UI](#715-animated-ui)
   - 7.16 [Web UI](#716-web-ui)
8. [Non-Functional Requirements](#8-non-functional-requirements)
9. [Technical Architecture](#9-technical-architecture)
10. [Testing Strategy](#10-testing-strategy)
11. [Distribution & Release](#11-distribution--release)
12. [Success Metrics](#12-success-metrics)
13. [Milestones](#13-milestones)
14. [Risks & Mitigations](#14-risks--mitigations)
15. [Open Questions](#15-open-questions)
16. [Appendix A: Protected Path Tables](#appendix-a-protected-path-tables)
17. [Appendix B: Configuration Reference](#appendix-b-configuration-reference)
18. [Appendix C: Glossary](#appendix-c-glossary)

---

## 1. Summary

SmartTrash is an interactive terminal tool that finds and removes **regenerable developer junk**: dependency folders (`node_modules`, `.venv`, `vendor`), build outputs (`target`, `dist`, `.next`, `build`), tool caches (`~/.npm`, Go build cache, Gradle, Xcode DerivedData), and OS clutter (`.DS_Store`, `Thumbs.db`). It covers a single project, a set of workspace folders, the home directory, or, with the user's explicit permission, every local drive on the machine.

Before any scan, SmartTrash **identifies the host operating system** (macOS, Windows, Linux, including distro, WSL, and container detection) and loads a **built-in, non-overridable protection table** for that OS. Paths like `/`, `/System`, `C:\Windows\System32`, `/usr`, `/etc`, `Program Files`, and the user's home root can never be deleted, whatever the configuration, flags, or user selection say.

Users run a **one-time setup wizard** that detects the system, installed toolchains, and likely project folders, and saves preferences. After that, a single `smarttrash` command opens an interactive TUI. In the TUI the user browses findings grouped by project or category, selects and deselects items, sees why each one was flagged and how to regenerate it, and cleans. By default, deleted items go to the OS Trash or Recycle Bin and can be restored with `smarttrash undo`.

---

## 2. Problem Statement

Developers pile up tens to hundreds of gigabytes of regenerable files:

- Every JavaScript project carries a `node_modules` folder, often 200 MB to 2 GB.
- Rust `target/`, Gradle `build/`, .NET `bin/obj`, and Python virtualenvs grow without limit.
- Global caches (npm, pnpm, Go, Cargo, Maven, Gradle, pip, Homebrew, Xcode) sit quietly in hidden folders and often reach 20–100 GB on their own.
- Abandoned side projects keep their dependencies for years.

**Current options fall short:**

| Option | Problem |
|---|---|
| Manual `rm -rf` / Explorer delete | Tedious, error-prone, and one typo can be catastrophic. No overview of what is reclaimable. |
| `npkill` | JavaScript (`node_modules`) only. |
| `kondo` and similar | Project artifacts only. No global caches, no OS awareness, no undo. |
| OS cleaners (Storage settings, CleanMyMac, BleachBit) | Don't understand developer artifacts. Platform-specific. Not terminal-native. |
| Tool-native commands (`go clean -cache`, `npm cache clean`) | One tool at a time. Developers forget they exist. No unified view. |

There is no **single, cross-platform, safety-first, interactive** tool that gives developers a complete picture of their reclaimable space and lets them clean it with confidence.

---

## 3. Goals and Non-Goals

### 3.1 Goals

| ID | Goal |
|----|------|
| G1 | **Safety first.** Never delete an OS, system, application, credential, or user-critical path. This is guaranteed by design (tiered protection, allowlist-based deletion, fail-closed checks), not by convention. |
| G2 | **Complete detection.** Recognize junk across 25+ ecosystems, at both project level and global-cache level, with low false positives through context validation. |
| G3 | **Interactive control.** Fast, keyboard-driven TUI for browsing, filtering, sorting, selecting, and deselecting individual items. |
| G4 | **Flexible scope.** From the current folder up to the whole system. Whole-system scanning needs explicit, recorded consent. |
| G5 | **Set up once.** A guided first-run wizard, then a single command for daily use. |
| G6 | **Reversible by default.** Move to Trash/Recycle Bin, keep a session journal, and support `undo`. |
| G7 | **Cross-platform.** One codebase and one static binary per OS/arch. macOS, Windows, and Linux are first-class targets. |
| G8 | **Scriptable.** Non-interactive mode with JSON output and safe defaults for CI and automation. |

### 3.2 Non-Goals (v1)

- General personal-file cleaning (photos, duplicate finder). Large files and folders are *reported* by the deep scan (view-only), never deleted. Old installers in Downloads are the only personal-folder items offered, always as caution.
- Uninstalling applications, cleaning the Windows Registry, or "system optimization".
- Cleaning areas that need root/Administrator rights (system logs, package-manager caches under `/var`, `C:\Windows\Temp`, `Windows.old`). The deep scan *shows* them as view-only with the right command to run.
- A graphical (GUI) app.
- Background daemon or scheduled auto-cleaning (planned post-v1).
- Removing installed toolchain versions (old Node versions, Rust toolchains, Xcode simulator runtimes). Planned post-v1.
- Support for other operating systems (BSD, Solaris). These run in **read-only mode**: scan and report, no deletion.

---

## 4. Target Users

| Persona | Description | Key Needs |
|---|---|---|
| **Polyglot developer** | Works across JS/TS, Go, Rust, and Python with 50+ repos on a 256–512 GB laptop. | One view across all projects. Stale-project detection. Fast cleaning. |
| **Mobile developer** | iOS + Android. Xcode and Gradle eat disk space. | DerivedData, DeviceSupport, simulator caches, Gradle caches, CocoaPods. |
| **Windows developer** | .NET + Node on Windows 11, sometimes inside WSL2. | `bin/obj`, `node_modules` with long paths, Recycle Bin integration, WSL awareness. |
| **DevOps / CI maintainer** | Manages self-hosted runners and build machines. | Non-interactive mode, JSON output, deterministic safe defaults, exit codes. |
| **Cautious user** | Has been burned by a cleaner before. | Explanations, dry runs, undo, a visible guarantee of what will *never* be touched. |

---

## 5. User Stories

| ID | As a… | I want to… | So that… |
|----|-------|------------|----------|
| US-01 | developer | run `smarttrash` in my workspace and see all junk with sizes | I can reclaim space in seconds |
| US-02 | developer | select and deselect individual items, whole projects, or whole categories | I keep what I'm actively using |
| US-03 | developer | see *why* an item was flagged and how to regenerate it | I trust the tool's decisions |
| US-04 | developer | scan my entire machine after explicitly granting permission | I find junk in places I forgot about |
| US-05 | cautious user | be guaranteed that system folders can never be deleted | I can use the tool without fear |
| US-06 | developer | undo a cleanup | I can recover from a mistake |
| US-07 | developer | have recently active projects deselected automatically | I don't break what I'm working on today |
| US-08 | developer | exclude or protect specific folders permanently | sensitive projects are never touched |
| US-09 | CI maintainer | run a non-interactive cleanup with JSON output | I can automate runner hygiene |
| US-10 | developer | clean global caches using each tool's own clean command | caches are cleared the way their maintainers intend |
| US-11 | new user | go through a short guided setup once | later runs need no flags or thinking |
| US-12 | developer | define custom junk rules for my in-house tooling | the tool fits my stack |
| US-13 | developer | see real reclaimable space (hardlink-aware) | pnpm and other hardlinked stores don't inflate the numbers |
| US-14 | developer | permanently free space from earlier trashed sessions | I reclaim disk without emptying my whole Trash |

---

## 6. Safety Principles

These principles override every other requirement. If a feature conflicts with them, the feature changes.

1. **Allowlist deletion, not denylist.** Only items matched by a *rule* (built-in, or a validated custom rule) can be deleted. SmartTrash is not a file manager: users cannot pick arbitrary paths to delete.
2. **Protection is hard-coded and only additive.** Built-in protected paths are compiled into the binary. Configuration can *add* protections and never remove them.
3. **Fail closed.** Any error, ambiguity, or uncertainty during safety evaluation (unresolvable path, unknown OS, failed stat, changed inode) means **do not delete**.
4. **Defense in depth.** The safety guard runs at three points: when a path is scanned, when a candidate is created, and **again right before deletion**.
5. **Reversible by default.** The default action is Move to Trash. Permanent deletion is an explicit opt-in.
6. **Explicit consent for scope expansion.** Whole-system scanning needs a recorded, revocable permission.
7. **Least privilege.** Refuse to run as root/Administrator unless explicitly overridden. Even then, every protection still applies.
8. **Transparency.** Every finding explains itself. Every deletion is journaled.

---

## 7. Functional Requirements

Priority key: **P0** = required for v1.0, **P1** = should ship in v1.0, **P2** = post-v1.

### 7.1 Platform Detection

SmartTrash identifies the host system **before** loading any rule or scanning any path. Detection results drive the protection tables, global-cache paths, trash backend, and setup defaults.

| ID | Requirement | Priority |
|----|-------------|----------|
| FR-PLAT-01 | Detect OS family from `runtime.GOOS` and **verify** it with OS-specific signals (below). If they disagree or verification fails, run in **read-only mode**. | P0 |
| FR-PLAT-02 | Detect architecture (`amd64`, `arm64`), OS version, and (on Linux) distro. | P0 |
| FR-PLAT-03 | Resolve system directories through **native APIs first** (Windows `SHGetKnownFolderPath` / `GetWindowsDirectoryW`, Go's `os.UserHomeDir`). Environment variables are a fallback only, because they can be spoofed. | P0 |
| FR-PLAT-04 | Detect privilege level (root/`euid==0`, elevated Windows token) and `sudo` context (`SUDO_USER`). | P0 |
| FR-PLAT-05 | Enumerate local volumes and mounts with filesystem type and kind (internal, removable, network, pseudo). | P0 |
| FR-PLAT-06 | Detect special environments: WSL1/WSL2, containers (Docker/Podman/LXC), NixOS, immutable distros (Silverblue/ostree), and macOS Full Disk Access status. | P1 |
| FR-PLAT-07 | Detect installed developer toolchains (binaries on `PATH` plus known cache directories) to drive category suggestions. | P1 |
| FR-PLAT-08 | Unsupported OS (`freebsd`, `openbsd`, and others): scan and report are allowed. Clean commands are disabled with a clear message. | P0 |

**Per-OS detection signals**

| | macOS | Linux | Windows |
|---|---|---|---|
| Verification | `/System/Library/CoreServices/SystemVersion.plist` exists and parses | `/etc/os-release` or `/usr/lib/os-release` exists and parses | `GetWindowsDirectoryW` returns an existing dir containing `System32` |
| Version | `ProductVersion` from the plist (fallback: `sysctl kern.osproductversion`) | `ID`, `ID_LIKE`, `VERSION_ID`, `PRETTY_NAME` | `RtlGetVersion` (major/minor/build) |
| Arch notes | Apple Silicon vs Intel (affects Homebrew prefix `/opt/homebrew` vs `/usr/local`) | — | x64 vs ARM64. `Program Files (x86)` presence. |
| Volumes | `getfsstat`: `f_fstypename`, `MNT_LOCAL`, `/Volumes/*` | `/proc/self/mountinfo`: fs type, mount options | `GetLogicalDrives` + `GetDriveTypeW` (fixed, removable, remote) |
| Privilege | `euid == 0` | `euid == 0` | `TokenElevation` on the process token |
| Special | Full Disk Access probe (attempt to read a TCC-protected path such as `~/Library/Safari`; `EPERM` means not granted). Firmlink layout (`/System/Volumes/Data`). | WSL: `/proc/sys/kernel/osrelease` contains `microsoft` or `WSL_DISTRO_NAME` is set. Container: `/.dockerenv`, `/run/.containerenv`, cgroup hints. NixOS: `/nix/store`. ostree: `/ostree`. | OneDrive known folder. Developer Mode (informational). Long-path support (`LongPathsEnabled`). |

**Detected `SystemInfo` model (example)**

```json
{
  "os": "darwin",
  "os_name": "macOS",
  "version": "26.2",
  "arch": "arm64",
  "distro": null,
  "home": "/Users/dev",
  "elevated": false,
  "sudo_user": null,
  "environment": { "wsl": false, "container": false, "full_disk_access": false },
  "volumes": [
    { "mount": "/", "fs": "apfs", "kind": "internal", "scan": true },
    { "mount": "/Volumes/Backup", "fs": "apfs", "kind": "removable", "scan": false }
  ],
  "toolchains": ["node", "pnpm", "go", "cargo", "python3", "uv", "xcodebuild", "docker"],
  "mode": "full"
}
```

---

### 7.2 First-Run Setup Wizard

The user must complete setup before the first clean. After that, `smarttrash` launches straight into the dashboard.

| ID | Requirement | Priority |
|----|-------------|----------|
| FR-SETUP-01 | Launching `smarttrash` (or running any `clean`) without a config file starts the setup wizard in interactive terminals. Non-interactive invocations fail with exit code `2` and the message: run `smarttrash setup` or `smarttrash setup --defaults`. | P0 |
| FR-SETUP-02 | The wizard has 7 steps (below), with Back/Next navigation, and can be cancelled at any point without writing anything. | P0 |
| FR-SETUP-03 | `smarttrash setup --defaults` writes a safe default config non-interactively (scope: current directory, mode: trash, risk: safe). Intended for CI. | P0 |
| FR-SETUP-04 | `smarttrash setup` re-runs the wizard pre-filled with current values. `--reset` starts from defaults. | P1 |
| FR-SETUP-05 | The wizard auto-discovers likely project roots: `~/code`, `~/dev`, `~/src`, `~/projects`, `~/workspace`, `~/Developer`, `~/repos`, `~/go/src`, `~/IdeaProjects`, `~/AndroidStudioProjects`, `~/source/repos`, `~/Documents/GitHub`. It suggests any folder that has more than 2 git repos within depth 3. | P1 |
| FR-SETUP-06 | Config is written atomically (temp file + rename) with mode `0600` on Unix. | P0 |

**Wizard steps**

```mermaid
flowchart LR
    A[1. Welcome] --> B[2. System check]
    B --> C[3. Safety review]
    C --> D[4. Scan scope]
    D -->|system scope chosen| D2[4b. System-scan consent]
    D --> E[5. Ecosystems]
    D2 --> E
    E --> F[6. Cleaning preferences]
    F --> G[7. Summary & save]
    G --> H[Offer first scan]
```

| Step | Content |
|---|---|
| 1. Welcome | What SmartTrash does, and what it will **never** do. Link to protection docs. |
| 2. System check | Detected OS/version/arch, user, privilege, home, volumes, special environments, Full Disk Access (macOS), trash availability per volume, git availability. Unsupported or unverified OS shows a read-only mode notice. Elevated shows a warning and requires `--allow-elevated`. |
| 3. Safety review | Summary of built-in protected zones for this OS (counts per tier, expandable list). The user may **add** extra protected paths. A visible note says built-in protections cannot be removed. |
| 4. Scan scope | Pick the default scope: *Current directory*, *Selected folders* (multi-select from auto-discovered roots plus custom paths), *Home directory*, or *Entire system*. Options: include removable drives (default off), network drives (default off), cloud-synced folders (default off). |
| 4b. Consent | Only when *Entire system* is chosen: explains what is scanned, what is skipped, and that system paths stay protected. The user must **type `scan system`** to grant. Stored with a timestamp and revocable with `smarttrash config set permissions.system_scan false`. |
| 5. Ecosystems | Categories pre-selected from detected toolchains (JavaScript, Python, Go, Rust, JVM, Apple, .NET, Flutter, Ruby, PHP, Elixir, Haskell, Zig, C/C++, Infra, Game engines, Global caches, OS junk). The user toggles them. |
| 6. Preferences | Delete mode (Trash (default) / Permanent), stale threshold (default **14 days**), minimum item size (default **1 MB**), typed-confirmation threshold (default **10 GB**), allow native clean commands for global caches (default off). |
| 7. Summary | Review all choices. Show the config file path. Save. Offer "Run first scan now?". |

**Mockup: Step 2**

```
┌ SmartTrash Setup · Step 2 of 7: System check ─────────────────────────────┐
│                                                                           │
│  ✔ Operating system   macOS 26.2 · arm64 (Apple Silicon)                  │
│  ✔ User               dev (not elevated)                                  │
│  ✔ Home               /Users/dev                                          │
│  ✔ Volumes            Macintosh HD (APFS, internal)                       │
│                       Backup (APFS, removable) · skipped by default       │
│  ! Full Disk Access   not granted · some folders will be skipped          │
│                       (optional; see `smarttrash doctor`)                 │
│  ✔ Trash              available on all local volumes                      │
│  ✔ git                found (used to detect tracked files)                │
│  ✔ Protection table   macOS · 63 built-in protected paths loaded          │
│                                                                           │
│                                          [ ← Back ]   [ Continue → ]       │
└───────────────────────────────────────────────────────────────────────────┘
```

---

### 7.3 Safety & Protection Layer

The protection layer is the most important part of SmartTrash. It is implemented as an isolated package (`internal/safety`) with no dependencies on the TUI or rules, and it carries a 100% branch-coverage release gate.

#### 7.3.1 Protection Tiers

| Tier | Name | Walked by scanner? | Deletion inside? | Examples |
|---|---|---|---|---|
| **0** | **Forbidden** | No, never read | No, never, no exceptions | `/System`, `/usr`, `/etc`, `/proc`, `C:\Windows`, `Program Files`, `~/.ssh`, `~/.gnupg`, `.git/` |
| **1** | **Restricted** | No, not walked. Only exact built-in paths are probed. | Only exact paths in the **built-in** global-cache allowlist | `~/Library`, `%LOCALAPPDATA%`, `%APPDATA%`, `~/.cache`, `~/.npm`, `~/.cargo`, `~/.gradle`, toolchain homes |
| **2** | **Anchor** | Yes | Descendants deletable if rule-matched. The anchor itself and its ancestors are **never** deletable. | `/`, drive roots, `/Users`, `/home`, `~`, `~/Documents`, `~/Desktop`, `~/Downloads`, configured scan roots, every git work-tree root, mount points |

**Universal invariant:** a deletion target can never be **equal to, or an ancestor of**, any Tier 0, 1, or 2 path.

Why Tier 1 is not walked: folders like `~/.vscode/extensions`, `~/.nvm/versions/node/*/lib/node_modules`, `/Applications/*.app`, and `Program Files\*\resources` contain real `node_modules` and `build` directories that applications need. Walking them would produce dangerous false positives. Global caches inside Tier 1 are reached only through **exact, built-in paths** (for example `~/Library/Developer/Xcode/DerivedData`), never through pattern matching. Custom rules can never target Tier 1.

See [Appendix A](#appendix-a-protected-path-tables) for the full per-OS tables.

#### 7.3.2 Guard Requirements

| ID | Requirement | Priority |
|----|-------------|----------|
| FR-SAFE-01 | Built-in protection tables are Go source compiled into the binary, not loaded from files. | P0 |
| FR-SAFE-02 | User config can add protected paths (any tier) and can never remove or downgrade built-ins. | P0 |
| FR-SAFE-03 | **Canonicalization** before every check: make absolute; clean `.`/`..`; resolve symlinks in **parent** components (never the leaf); fold case on case-insensitive filesystems (APFS default, NTFS); normalize Unicode (NFC/NFD on macOS); on Windows, expand 8.3 short names (`PROGRA~1`) with `GetLongPathNameW`, normalize `\\?\` and `\\.\` prefixes, and reject UNC/device paths unless explicitly in scope; on macOS, map firmlinks (`/System/Volumes/Data/Users/...` → `/Users/...`). | P0 |
| FR-SAFE-04 | Reject volume roots, drive roots, mount points, and any path shallower than the per-OS **minimum depth** (Unix: 3 components, e.g. `/Users/dev/x`; Windows: drive + 2 components, e.g. `C:\Users\dev\x`). | P0 |
| FR-SAFE-05 | Reject any candidate that **contains** a `.git`, `.hg`, or `.svn` entry (a repository is never junk). | P0 |
| FR-SAFE-06 | Reject any candidate that contains **git-tracked files** (see FR-RULE-07). | P0 |
| FR-SAFE-07 | Reject paths inside SmartTrash's own config/state directories. | P0 |
| FR-SAFE-08 | Reject paths owned by a different user (Unix uid mismatch, or Windows owner SID mismatch) unless running elevated with `--allow-elevated`. | P1 |
| FR-SAFE-09 | When the OS is unknown or unverified, `CheckDeletable` always denies (read-only mode). | P0 |
| FR-SAFE-10 | `smarttrash protect check <path>` explains the verdict: allowed or denied, which tier and table entry matched, and the canonical path. | P0 |
| FR-SAFE-11 | Refuse to start when elevated (root/Administrator) unless `--allow-elevated` is passed. Under `sudo`, warn that `$HOME` may not be the invoking user's home. | P0 |
| FR-SAFE-12 | Every guard decision is logged at debug level with the rule that produced it. | P1 |

#### 7.3.3 Guard Algorithm (reference)

```go
// CheckDeletable returns Allow only when every check passes. Any error → Deny.
func (g *Guard) CheckDeletable(raw string) Verdict {
    if g.platform.Mode() != ModeFull {
        return Deny("read-only mode: OS not verified")
    }
    p, err := g.canonicalize(raw) // abs, clean, parent-symlink resolve, case/unicode fold, 8.3 expand
    if err != nil {
        return Deny("cannot canonicalize: " + err.Error())
    }
    if g.isVolumeRoot(p) || g.isMountPoint(p) || depth(p) < g.minDepth {
        return Deny("root, mount point, or too shallow")
    }
    for _, pp := range g.protected { // built-in ∪ user-added, all tiers
        switch {
        case pp.Equal(p) || pp.IsDescendantOf(p): // p would contain a protected path
            return Deny("contains protected path " + pp.Path)
        case pp.Tier == Tier0 && p.IsDescendantOf(pp):
            return Deny("inside forbidden zone " + pp.Path)
        case pp.Tier == Tier1 && p.IsDescendantOf(pp) && !g.builtinAllow.Contains(p):
            return Deny("inside restricted zone " + pp.Path)
        }
    }
    if g.isOwnStateDir(p) || g.containsVCSDir(p) {
        return Deny("tool state or repository")
    }
    return Allow()
}
```

#### 7.3.4 Filesystem Hazards

| Hazard | Required handling |
|---|---|
| Symlinks | Never followed during scan or delete. Deleting a symlink removes the link only. |
| Windows junctions / reparse points | Detected through `FILE_ATTRIBUTE_REPARSE_POINT`. Never traversed. Removed as links only. |
| Hardlinks | Sized with (dev, inode) deduplication (see FR-SCAN-08). |
| Cloud placeholders (OneDrive, iCloud dataless, Dropbox) | Never opened or read. `stat` only. Skipped by default. Windows: `RECALL_ON_DATA_ACCESS`/`RECALL_ON_OPEN`/`OFFLINE` attributes. macOS: `SF_DATALESS`. |
| macOS bundles (`.app`, `.photoslibrary`, `.musiclibrary`, `.fcpbundle`, `.logicx`, `.sparsebundle`, `.pages`/`.key`/`.numbers`) | Treated as opaque files, never descended into. |
| Long paths (Windows) | All Windows file operations use `\\?\`-prefixed paths internally to handle deeply nested `node_modules`. |
| Read-only files | Go module cache and Windows read-only attributes: clear the attribute only on items already approved for deletion, never elsewhere. |
| TOCTOU (path changed between scan and delete) | Pre-delete revalidation (FR-CLEAN-05). |

---

### 7.4 Scan Scopes & Permissions

| Scope | What is walked | Permission needed |
|---|---|---|
| `project` | The current working directory (or given `PATH...`) | None |
| `roots` | Folders configured in setup (`scope.roots`) | None |
| `home` | User home directory (Tier 1 zones skipped; global caches probed directly) | None |
| `system` | All local, fixed volumes. Unix: walk from `/` skipping Tier 0/1. Windows: every fixed drive. | `permissions.system_scan = true` (granted in setup) |

| ID | Requirement | Priority |
|----|-------------|----------|
| FR-SCOPE-01 | Support the four scopes above, selectable from the dashboard, `--scope`, or config default. | P0 |
| FR-SCOPE-02 | `system` scope without recorded consent prompts for consent (interactive) or fails with exit code `4` (non-interactive). | P0 |
| FR-SCOPE-03 | Global caches are included in `home` and `system` scopes, and in `roots`/`project` only with `--global-caches`. | P0 |
| FR-SCOPE-04 | Removable, network, and cloud-synced locations are excluded unless enabled in config or by flag. | P0 |
| FR-SCOPE-05 | WSL: Windows drives under `/mnt/<letter>` are skipped by default. If included, Windows protection tables are applied to them as mapped paths. | P1 |
| FR-SCOPE-06 | macOS without Full Disk Access: TCC-protected locations are skipped silently and counted. `doctor` explains how to grant access. | P1 |
| FR-SCOPE-07 | Excludes: config globs (`scope.exclude`, doublestar syntax) and `.smarttrashkeep` marker files. A marker excludes the directory it sits in and everything below. | P0 |

---

### 7.5 Junk Detection Engine

#### 7.5.1 Rule Model

Every finding comes from a **rule**. Rules are data: the built-in catalog is an embedded TOML file, and custom rules use the same schema.

```toml
[[rule]]
id           = "node-modules"
name         = "Node.js dependencies"
category     = "javascript"
kind         = "dir"                        # dir | file | global
names        = ["node_modules"]             # exact basenames (or globs with `glob = true`)
markers_any  = ["package.json"]             # at least one must exist in the PARENT dir
contains_any = []                           # at least one must exist INSIDE the match (optional)
requires_vcs_ignored = false                # true → must be git-ignored or untracked (generic names)
risk         = "moderate"                   # safe | moderate | caution
regenerate   = "npm install · pnpm install · yarn · bun install"
description  = "Installed packages; recreated from package.json + lockfile."
```

**Global-cache rule example:**

```toml
[[rule]]
id         = "go-build-cache"
name       = "Go build cache"
category   = "global-caches"
kind       = "global"
paths.darwin  = ["{go env GOCACHE}", "~/Library/Caches/go-build"]
paths.linux   = ["{go env GOCACHE}", "$XDG_CACHE_HOME/go-build", "~/.cache/go-build"]
paths.windows = ["{go env GOCACHE}", "%LOCALAPPDATA%\\go-build"]
native     = ["go", "clean", "-cache"]      # optional native strategy
risk       = "safe"
regenerate = "Rebuilt automatically on next `go build`."
```

#### 7.5.2 Requirements

| ID | Requirement | Priority |
|----|-------------|----------|
| FR-RULE-01 | Embedded built-in catalog (`go:embed`). Every rule has an id, name, category, risk, regenerate hint, and description. | P0 |
| FR-RULE-02 | **Context validation:** project rules must satisfy `markers_any` (parent) and/or `contains_any` (inside). A rule with neither is rejected at load time unless `allow_unanchored = true`, which forces `risk = caution`. | P0 |
| FR-RULE-03 | **Generic names** (`build`, `dist`, `out`, `bin`, `obj`, `vendor`, `target`, `env`, `deps`, `Library`, `Temp`) **must** have a marker. `build`/`dist`/`out`/`vendor` also require `requires_vcs_ignored = true`. | P0 |
| FR-RULE-04 | Three **risk levels** drive defaults and warnings (table below). | P0 |
| FR-RULE-05 | **Stale detection:** compute *project last activity* as the newest mtime among the parent's marker files, lockfiles, top-level source files, `.git/HEAD`, and `.git/index`. Projects active within `stale_days` get an "active" badge and are not pre-selected. | P0 |
| FR-RULE-06 | Matches are **pruned**: once a directory matches, the scanner does not descend into it for more matches. Nested `node_modules` are part of the parent's size. | P0 |
| FR-RULE-07 | **Git awareness:** when a candidate is inside a git work tree, check for tracked files (`git ls-files -z -- <path>`, 5 s timeout). Fallback: go-git index read. If any tracked file exists, the candidate is excluded. If git cannot be consulted and the rule has `requires_vcs_ignored`, the candidate becomes `caution`. | P0 |
| FR-RULE-08 | **Custom rules** in config, validated against the schema plus the guard: cannot target Tier 0/1, cannot use wildcard-only names, cannot match protected basenames (`.git`, `.ssh`, and so on). | P1 |
| FR-RULE-09 | Users can disable built-in rules by id or whole categories. | P0 |
| FR-RULE-10 | `smarttrash rules test <path>` shows which rule (if any) matches a path and why each validation step passed or failed. | P1 |
| FR-RULE-11 | Rule packs versioned with the binary. The catalog version is shown in `smarttrash version`. | P1 |

**Risk levels**

| Risk | Meaning | Default selection | UI treatment |
|---|---|---|---|
| `safe` | Pure cache/build output, regenerated automatically on next build/run. | Selected | Green badge |
| `moderate` | Needs an explicit reinstall or rebuild (network download, minutes of work). | Selected **only if project is stale** | Yellow badge + regenerate command |
| `caution` | Expensive to regenerate, or occasionally holds irreplaceable data (e.g. Xcode Archives with dSYMs, committed `vendor/`, module caches). | Never pre-selected | Red badge + warning in details. Interactive-only deletion. |

---

### 7.6 Built-in Junk Catalog

> Each entry lists the match, the validation required, and the risk. "Parent marker" means a file that must exist next to the match. This catalog is the v1 baseline; adding rules is a routine contribution.

#### 7.6.1 Project-Level Artifacts

| Ecosystem | Match | Validation | Risk | Regenerate |
|---|---|---|---|---|
| **JavaScript / TS** | `node_modules/` | Parent: `package.json` | moderate | `npm/pnpm/yarn/bun install` |
| | `.next/` | Parent: `package.json` or `next.config.*` | safe | `next build` / `next dev` |
| | `.nuxt/`, `.output/` | Parent: `nuxt.config.*` | safe | `nuxt build` |
| | `.svelte-kit/` | Parent: `svelte.config.*` | safe | `vite build` |
| | `.angular/cache/` | Parent: `angular.json` | safe | automatic |
| | `.turbo/`, `.parcel-cache/`, `.cache/` | Parent: `package.json` | safe | automatic |
| | `.expo/` | Parent: `app.json` or `app.config.*` | safe | automatic |
| | `storybook-static/` | Parent: `package.json` + `.storybook/` | safe | `build-storybook` |
| | `coverage/`, `.nyc_output/` | Parent: `package.json` | safe | re-run tests |
| | `dist/`, `build/`, `out/` | Parent: `package.json` + git-ignored/untracked | moderate | project build script |
| | `.eslintcache`, `npm-debug.log*`, `yarn-error.log`, `pnpm-debug.log*` | Parent: `package.json` | safe | — |
| **Python** | `__pycache__/` | Contains `*.pyc` | safe | automatic |
| | `.pytest_cache/`, `.mypy_cache/`, `.ruff_cache/`, `.hypothesis/`, `.ipynb_checkpoints/` | Self-identifying name | safe | automatic |
| | `.tox/`, `.nox/` | Parent: `tox.ini` / `noxfile.py` / `pyproject.toml` | safe | `tox` / `nox` |
| | `.venv/`, `venv/`, `env/`, `.env/` (dir only) | **Contains `pyvenv.cfg`** | moderate | `python -m venv` / `uv sync` / `poetry install` |
| | `*.egg-info/`, `build/`, `dist/` | Parent: `setup.py`/`pyproject.toml` + git-ignored | moderate | `pip install -e .` / `python -m build` |
| **Rust** | `target/` | Parent: `Cargo.toml` **and** contains `CACHEDIR.TAG` or `debug/`/`release/` | moderate | `cargo build` |
| **Go** | `vendor/` | Parent: `go.mod` + contains `modules.txt` + **not tracked** | caution | `go mod vendor` |
| **JVM (Gradle)** | `.gradle/`, `build/`, `.kotlin/` | Parent: `build.gradle(.kts)` / `settings.gradle(.kts)` | safe | `gradle build` |
| **JVM (Maven)** | `target/` | Parent: `pom.xml` | safe | `mvn package` |
| **JVM (IntelliJ)** | `out/` | Parent: `*.iml` or `.idea/` + git-ignored | moderate | IDE build |
| **Android** | `.cxx/`, `.externalNativeBuild/`, `app/build/` | Parent: `build.gradle(.kts)` | safe | Gradle sync |
| **.NET** | `bin/`, `obj/` | Parent: `*.csproj` / `*.fsproj` / `*.vbproj` / `*.sln` | safe | `dotnet build` |
| **Swift / iOS** | `.build/` | Parent: `Package.swift` | safe | `swift build` |
| | `Pods/` | Parent: `Podfile` + not tracked | moderate | `pod install` |
| | `Carthage/Build/` | Parent: `Cartfile` | moderate | `carthage bootstrap` |
| **Dart / Flutter** | `.dart_tool/`, `build/` | Parent: `pubspec.yaml` | safe | `flutter pub get` / `flutter build` |
| **Ruby** | `vendor/bundle/` | Parent: `Gemfile` + not tracked | moderate | `bundle install` |
| | `.yardoc/`, `coverage/` | Parent: `Gemfile` | safe | — |
| **PHP** | `vendor/` | Parent: `composer.json` + contains `autoload.php` + not tracked | moderate | `composer install` |
| **Elixir** | `_build/`, `deps/` | Parent: `mix.exs` | moderate | `mix deps.get && mix compile` |
| **Haskell** | `.stack-work/` | Parent: `stack.yaml` | safe | `stack build` |
| | `dist-newstyle/` | Parent: `*.cabal` / `cabal.project` | safe | `cabal build` |
| **Zig** | `.zig-cache/`, `zig-cache/`, `zig-out/` | Parent: `build.zig` | safe | `zig build` |
| **C / C++** | `cmake-build-*/` | Parent: `CMakeLists.txt` | safe | CMake |
| | `build/` | Parent: `CMakeLists.txt` + contains `CMakeCache.txt` | safe | CMake |
| **Infra** | `.terraform/` | Parent: `*.tf` | moderate | `terraform init` |
| | `.serverless/` | Parent: `serverless.yml` | safe | `sls package` |
| | `.aws-sam/` | Parent: `template.yaml` / `samconfig.toml` | safe | `sam build` |
| | `cdk.out/` | Parent: `cdk.json` | safe | `cdk synth` |
| **Unity** | `Library/`, `Temp/`, `Obj/`, `Logs/` | Parent contains `ProjectSettings/ProjectVersion.txt` | moderate | Reopen in Unity |
| **Unreal** | `Intermediate/`, `DerivedDataCache/`, `Binaries/` | Parent: `*.uproject` | moderate | Rebuild in editor |
| **Godot** | `.godot/` | Parent: `project.godot` | safe | Reopen in Godot |

#### 7.6.2 Global Caches (probed by exact path, Tier 1 allowlist)

| Cache | macOS | Linux | Windows | Risk | Native strategy |
|---|---|---|---|---|---|
| npm | `~/.npm/_cacache` | `~/.npm/_cacache` | `%LOCALAPPDATA%\npm-cache\_cacache` | safe | `npm cache clean --force` |
| Yarn v1 | `~/Library/Caches/Yarn` | `~/.cache/yarn` | `%LOCALAPPDATA%\Yarn\Cache` | safe | `yarn cache clean` |
| Yarn Berry | `~/.yarn/berry/cache` | same | `%USERPROFILE%\.yarn\berry\cache` | safe | `yarn cache clean --mirror` |
| pnpm store | `~/Library/pnpm/store` | `~/.local/share/pnpm/store` | `%LOCALAPPDATA%\pnpm\store` | caution | **`pnpm store prune`** (preferred) |
| Bun | `~/.bun/install/cache` | same | `%USERPROFILE%\.bun\install\cache` | safe | `bun pm cache rm` |
| Deno | `~/Library/Caches/deno` | `~/.cache/deno` | `%LOCALAPPDATA%\deno` | safe | — |
| Go build cache | `go env GOCACHE` | `go env GOCACHE` | `go env GOCACHE` | safe | `go clean -cache` |
| Go module cache | `go env GOMODCACHE` | same | same | caution | **`go clean -modcache`** (native only: files are read-only) |
| Cargo | `~/.cargo/registry/{cache,src}`, `~/.cargo/git/checkouts` | same | `%USERPROFILE%\.cargo\…` | moderate | — (never `~/.cargo/bin`) |
| pip | `~/Library/Caches/pip` | `~/.cache/pip` | `%LOCALAPPDATA%\pip\Cache` | safe | `pip cache purge` |
| uv | `~/.cache/uv` | `~/.cache/uv` | `%LOCALAPPDATA%\uv\cache` | safe | `uv cache clean` |
| Poetry | `~/Library/Caches/pypoetry` | `~/.cache/pypoetry` | `%LOCALAPPDATA%\pypoetry\Cache` | safe | `poetry cache clear --all .` |
| Conda pkgs | `~/{miniconda3,anaconda3,miniforge3}/pkgs` | same | `%USERPROFILE%\{…}\pkgs` | moderate | `conda clean --all` |
| Gradle | `~/.gradle/caches`, `~/.gradle/wrapper/dists` (non-current versions) | same | `%USERPROFILE%\.gradle\…` | moderate | — |
| Maven | `~/.m2/repository` | same | `%USERPROFILE%\.m2\repository` | caution | — |
| NuGet | `~/.nuget/packages` | same | `%USERPROFILE%\.nuget\packages` | moderate | `dotnet nuget locals all --clear` |
| Composer | `~/Library/Caches/composer` | `~/.cache/composer` | `%LOCALAPPDATA%\Composer` | safe | `composer clear-cache` |
| Dart pub | `~/.pub-cache` | `~/.pub-cache` | `%LOCALAPPDATA%\Pub\Cache` | moderate | `dart pub cache clean` |
| Xcode DerivedData | `~/Library/Developer/Xcode/DerivedData` | — | — | safe | — |
| Xcode Archives | `~/Library/Developer/Xcode/Archives` | — | — | **caution** (dSYMs) | — |
| Device Support | `~/Library/Developer/Xcode/{iOS,watchOS,tvOS,visionOS} DeviceSupport` | — | — | safe | — |
| Simulator caches | `~/Library/Developer/CoreSimulator/Caches` | — | — | safe | `xcrun simctl delete unavailable` |
| Xcode cache | `~/Library/Caches/com.apple.dt.Xcode` | — | — | safe | — |
| SwiftPM | `~/Library/Caches/org.swift.swiftpm` | `~/.cache/org.swift.swiftpm` | — | safe | `swift package purge-cache` |
| CocoaPods | `~/Library/Caches/CocoaPods` | — | — | safe | `pod cache clean --all` |
| Carthage | `~/Library/Caches/org.carthage.CarthageKit` | — | — | safe | — |
| Homebrew | `brew --cache` (`~/Library/Caches/Homebrew`) | `~/.cache/Homebrew` | — | safe | `brew cleanup --prune=all` |
| Bazel | `/private/var/tmp/_bazel_$USER` | `~/.cache/bazel` | `%USERPROFILE%\_bazel_$USER` | moderate | `bazel clean --expunge` (per workspace) |
| ccache / sccache | `~/Library/Caches/{ccache,Mozilla.sccache}` | `~/.cache/{ccache,sccache}` | `%LOCALAPPDATA%\Mozilla\sccache` | safe | `ccache -C` |
| Playwright | `~/Library/Caches/ms-playwright` | `~/.cache/ms-playwright` | `%LOCALAPPDATA%\ms-playwright` | moderate | `npx playwright uninstall --all` |
| Puppeteer | `~/.cache/puppeteer` | same | `%USERPROFILE%\.cache\puppeteer` | moderate | — |
| Cypress | `~/Library/Caches/Cypress` | `~/.cache/Cypress` | `%LOCALAPPDATA%\Cypress\Cache` | safe | `cypress cache clear` |
| Electron | `~/Library/Caches/electron` | `~/.cache/electron` | `%LOCALAPPDATA%\electron\Cache` | safe | — |
| node-gyp | `~/Library/Caches/node-gyp` | `~/.cache/node-gyp` | `%LOCALAPPDATA%\node-gyp\Cache` | safe | — |
| JetBrains caches | `~/Library/Caches/JetBrains` | `~/.cache/JetBrains` | `%LOCALAPPDATA%\JetBrains` | safe | — |
| VS Code caches | `…/Code/{Cache,CachedData,CachedExtensionVSIXs,Code Cache,logs}` | under `~/.config/Code/` | under `%APPDATA%\Code\` | safe | — (never `User/` or `extensions/`) |
| Terraform plugins | `~/.terraform.d/plugin-cache` | same | `%APPDATA%\terraform.d\plugin-cache` | safe | — |
| Docker (opt-in) | — via CLI only — | | | moderate | `docker builder prune`, `docker image prune` (sizes from `docker system df`). **Never** touch `Docker.raw` / VM disks directly. |

Path resolution prefers the tool's own answer (`go env GOCACHE`, `npm config get cache`, `brew --cache`, `pnpm store path`). These commands run with a 3 s timeout and fall back to known defaults and env vars (`XDG_CACHE_HOME`, `GOCACHE`, `CARGO_HOME`, `GRADLE_USER_HOME`, and so on).

#### 7.6.3 OS & Editor Junk

| OS | Match | Risk |
|---|---|---|
| macOS | `.DS_Store` files (in walked areas) | safe |
| macOS | `._*` AppleDouble files on non-APFS/HFS volumes only | safe |
| macOS | `~/Library/Logs/DiagnosticReports` (user crash reports) | safe |
| macOS | `$TMPDIR` entries owned by the user and untouched for 7+ days | moderate |
| Windows | `Thumbs.db`, `ehthumbs.db` | safe |
| Windows | `%TEMP%` entries untouched for 7+ days | moderate |
| Windows | `%LOCALAPPDATA%\CrashDumps` | safe |
| Linux | `~/.cache/thumbnails` | safe |
| Linux | `/tmp` entries owned by the user and untouched for 7+ days | moderate |
| All | Log files larger than 50 MB inside detected projects (`*.log`, git-ignored) | moderate |

---

### 7.7 Scanner

| ID | Requirement | Priority |
|----|-------------|----------|
| FR-SCAN-01 | Concurrent directory walker with a bounded worker pool (default `max(4, 2×NumCPU)`, capped at 64, configurable). | P0 |
| FR-SCAN-02 | Never follow symlinks or reparse points. Use `Lstat` semantics throughout. | P0 |
| FR-SCAN-03 | Consult `Guard.CheckScannable` before entering any directory. Tier 0/1 zones, excludes, `.smarttrashkeep` subtrees, VCS internals (`.git/`), and opaque bundles are skipped. | P0 |
| FR-SCAN-04 | **Filesystem boundaries:** stay on the starting device by default (`one_file_system`). Skip pseudo filesystems (`proc`, `sysfs`, `devtmpfs`, `cgroup`, `overlay` in containers, `autofs`), network filesystems (`nfs`, `smbfs`, `afpfs`, `cifs`, `9p`, `fuse.sshfs`), and removable media, unless enabled. | P0 |
| FR-SCAN-05 | Prune on match (FR-RULE-06) and hand each candidate to the async **sizer**. | P0 |
| FR-SCAN-06 | Stream results to the TUI as they are found. Show the first result in ≤ 1 s on a typical project tree. | P0 |
| FR-SCAN-07 | Cancellable (`Esc`/`Ctrl+C`). Partial results remain usable. | P0 |
| FR-SCAN-08 | **Sizer** reports for each candidate: file count, apparent size, allocated size (Unix `st_blocks×512`; Windows cluster-rounded via `GetCompressedFileSizeW`), and **reclaimable size**, which excludes files whose hardlink count is > 1 unless every link is inside the selection. | P0 |
| FR-SCAN-09 | Permission-denied and I/O errors are skipped, counted, and summarized ("1,204 folders unreadable; see `smarttrash doctor`"). They never abort the scan. | P0 |
| FR-SCAN-10 | Max depth (`scope.max_depth`, default unlimited) and min item size (`general.min_size`) filters. | P1 |
| FR-SCAN-11 | Scan index cache (per-root snapshot with mtimes) for faster repeat scans. | P2 |

---

### 7.8 Interactive TUI

Built with **Bubble Tea**, **Bubbles**, and **Lip Gloss** (Charm).

#### 7.8.1 Screens

| Screen | Purpose |
|---|---|
| **Dashboard** | Last scan summary, reclaimable total, quick actions: *Scan current dir · Scan roots · Scan home · Scan system · History · Settings · Doctor*. |
| **Scanning** | Live progress: folders scanned, items found, reclaimable so far, current path (truncated), elapsed time, error count. `Esc` stops and keeps partial results. |
| **Results** | Main workspace (mockup below). A tree grouped **by project** or **by category** (toggle with `Tab`). Columns: checkbox, risk, size, last activity, category, path. |
| **Details pane** | Toggled with `d`: rule name and id, why it matched (marker evidence), regenerate command, risk explanation, file count, apparent vs reclaimable size, git status, last activity, canonical path. |
| **Review / Confirm** | Totals by risk, items needing reinstall grouped by tool, mode (Trash/Permanent), caution warnings. |
| **Cleaning** | Per-item progress, overall progress bar, bytes processed, failures as they happen. |
| **Summary** | Freed (permanent) or moved-to-Trash totals, failures with reasons, session id, hints for `undo` / `purge`. |
| **History** (P1) | Past sessions. Restore (`u`) or purge (`p`) a session. |
| **Settings** (P1) | Edit common config values in the TUI. |

#### 7.8.2 Results Mockup

```
 SmartTrash · Results          scope: roots (~/code, ~/work)       142 items · 38.4 GB found
 ─────────────────────────────────────────────────────────────────────────────────────────────
  [■] ▼ ~/code/shop-frontend                                     2.1 GB   94d ago
  [x]     node_modules              JS      moderate             1.8 GB
  [x]     .next                     JS      safe               310 MB
  [ ] ▶ ~/code/api-server           ● active                     1.4 GB    2d ago
  [x] ▶ ~/code/old-rust-cli                                      6.7 GB  311d ago
  [■] ▼ Global caches                                           18.9 GB
  [x]     Xcode DerivedData         Apple   safe                 9.2 GB
  [x]     npm cache                 JS      safe                 4.2 GB
  [ ]     Go module cache           Go      caution  !           3.1 GB
  [x]     Gradle caches             JVM     moderate             2.4 GB
 ─────────────────────────────────────────────────────────────────────────────────────────────
  Selected 97 items · 31.2 GB reclaimable    ␣ toggle  a all  n none  / filter  s sort  ⏎ clean  ? help
```

`[■]` = partially selected group, `[x]` = selected, `[ ]` = not selected.

#### 7.8.3 Key Bindings

| Key | Action |
|---|---|
| `↑`/`↓`, `k`/`j` | Move cursor |
| `PgUp`/`PgDn`, `g`/`G` | Page / jump to top/bottom |
| `→`/`l`, `←`/`h` | Expand / collapse group |
| `Space` | Toggle item (or whole group) |
| `a` / `n` / `i` | Select all visible / none / invert |
| `A` | Select all **safe** items only |
| `/` | Filter by path, name, or category (fuzzy) |
| `f` | Filter menu: risk, category, min size, older than |
| `s` | Cycle sort: size ↓, last activity ↑, name, path |
| `Tab` | Toggle grouping: project ⇄ category |
| `d` | Toggle details pane |
| `o` | Reveal in file manager (Finder / Explorer / `xdg-open`) |
| `x` | Exclude permanently (adds to config `scope.exclude`) |
| `Enter` | Proceed to review |
| `Esc` | Back / cancel |
| `?` | Help overlay |
| `q` / `Ctrl+C` | Quit (asks to confirm if a clean is in progress) |

#### 7.8.4 TUI Requirements

| ID | Requirement | Priority |
|----|-------------|----------|
| FR-TUI-01 | All screens and key bindings above (History/Settings are P1). | P0 |
| FR-TUI-02 | Virtualized list rendering. Stays responsive with 50,000+ candidates. | P0 |
| FR-TUI-03 | Selection totals update instantly and use reclaimable (hardlink-aware) size. | P0 |
| FR-TUI-04 | Works at 80×24 minimum and adapts to resize. The details pane becomes an overlay on narrow terminals. | P0 |
| FR-TUI-05 | Respects `NO_COLOR` and `--no-color`. Risk is shown as text, not only color. High-contrast theme. | P0 |
| FR-TUI-06 | `--plain` mode: line-based prompts with no alternate screen, for screen readers and dumb terminals. | P1 |
| FR-TUI-07 | Supports macOS Terminal/iTerm2/Ghostty, Windows Terminal, legacy conhost (degraded), common Linux terminals, tmux/screen, and SSH sessions. | P0 |
| FR-TUI-08 | Mouse support (click to toggle, wheel to scroll) when the terminal supports it. | P2 |

---

### 7.9 Cleaning

#### 7.9.1 Strategies

| Strategy | When | Behavior |
|---|---|---|
| **trash** (default) | Everything | Move to OS Trash/Recycle Bin. Reversible. Space is freed only once the Trash is emptied (or via `smarttrash purge`). |
| **permanent** | Opt-in (config or `--permanent`) | Custom safe remover. Frees space immediately. Not reversible. |
| **native** | Opt-in per rule, global caches only | Runs the tool's own clean command (e.g. `pnpm store prune`) with a timeout, output captured into the journal. |

#### 7.9.2 Trash Backends

| OS | Implementation |
|---|---|
| **macOS** | Same-volume `rename` into `~/.Trash` (home volume) or `/Volumes/<vol>/.Trashes/<uid>/` (other volumes). Collision-safe naming (`node_modules 2`, …). Finder "Put Back" metadata is not written in v1; restore goes through `smarttrash undo`. |
| **Linux** | [FreeDesktop Trash spec 1.0](https://specifications.freedesktop.org/trash-spec/latest/): `$XDG_DATA_HOME/Trash/{files,info}` with `.trashinfo` (URL-encoded `Path`, `DeletionDate`). Cross-device items use `$topdir/.Trash-$uid`. Restorable from file managers. |
| **Windows** | Shell `IFileOperation` (or `SHFileOperationW` with `FOF_ALLOWUNDO`) through `golang.org/x/sys/windows` syscalls, no CGO. Restorable from the Recycle Bin. |

| ID | Requirement | Priority |
|----|-------------|----------|
| FR-CLEAN-01 | Review screen before any deletion, then **a confirmation before every item** by default (`y` remove · `n` skip · `a` yes to all remaining · `q` stop). `a` never applies to **caution** items. In batch mode (`confirm_each = false`) one confirmation covers the batch; it must be **typed** (`delete`) when mode is permanent or the selection is ≥ 10 GB, and caution items are still asked one by one. | P0 |
| FR-CLEAN-02 | **Never silently fall back** from trash to permanent. If no trash is available for a volume, ask per volume (interactive) or fail that item (non-interactive). | P0 |
| FR-CLEAN-03 | **Windows Recycle Bin capacity check:** items bigger than the bin's quota would be deleted permanently by Windows. Detect this (`SHQueryRecycleBinW` + quota) and require explicit confirmation for those items. | P0 |
| FR-CLEAN-04 | Permanent remover: walks with `Lstat`, never follows symlinks/junctions, clears read-only attributes only on approved items, uses `\\?\` long paths on Windows, deletes in parallel within large trees. | P0 |
| FR-CLEAN-05 | **Pre-delete revalidation** right before each item: re-run `Guard.CheckDeletable`; confirm the path still exists with the same type and the same identity (Unix dev+inode, Windows volume serial + file ID); confirm rule markers still match. Any mismatch skips the item with reason "changed since scan". | P0 |
| FR-CLEAN-06 | Item-level concurrency (default 4). Each item is atomic from the journal's point of view: `started` → `done`/`failed`. | P0 |
| FR-CLEAN-07 | `Ctrl+C` during cleaning finishes the in-flight operation, stops queuing more, writes the journal, and shows a partial summary. | P0 |
| FR-CLEAN-08 | Locked/in-use files (common on Windows) produce a per-item failure with the locking reason when available. The rest continues. | P0 |
| FR-CLEAN-09 | For permanent mode, measure **actual freed space** per volume (`statfs`/`GetDiskFreeSpaceExW` before and after) alongside the estimate. | P1 |
| FR-CLEAN-10 | Native strategy: show the exact command in review, run without a shell (argv only), 10 min timeout, capture output to the journal. | P1 |
| FR-CLEAN-11 | Dry run (`--dry-run`) lists exactly what would be offered and performs no filesystem writes. Without a TTY, `clean` refuses (exit 4): deletion always needs a person to confirm. | P0 |

**Review mockup**

```
 Review · about to move 97 items (31.2 GB) to Trash
 ─────────────────────────────────────────────────────────────
   safe        81 items    22.9 GB
   moderate    16 items     8.3 GB   needs reinstall: npm ×9, pnpm ×3, pip ×3, cargo ×1
   caution      0 items

   Mode:  Move to Trash    (restore any time: smarttrash undo)
   Note:  Disk space is freed when the Trash is emptied, or run: smarttrash purge

   Confirmation:  ask me before every item   (caution items always ask)

   Enter start · p trash ⇄ permanent · c confirm each ⇄ once · Esc back
```

**Per-item confirmation mockup**

```
   ╭──────────────────────────────────────────────────────────────╮
   │  Remove item 3 of 97?                                        │
   │                                                              │
   │  node_modules  moderate                                      │
   │  ~/code/shop-api/node_modules                                │
   │  1.9 GB · 48,210 files · JavaScript / TypeScript             │
   │  Rebuild with: npm install                                   │
   │                                                              │
   │  → will be moved to the Trash                                │
   │                                                              │
   │  y yes, remove  ·  n skip  ·  a yes to all remaining  ·  q stop │
   ╰──────────────────────────────────────────────────────────────╯
```

---

### 7.10 History, Undo & Purge

| ID | Requirement | Priority |
|----|-------------|----------|
| FR-HIST-01 | Every clean session writes an append-only JSONL journal: session id, timestamps, scope, mode, tool/catalog version, and per item `{original_path, trash_path, rule_id, size, file_id, status, error}`. Entries are written **before** and **after** each operation, so a crash leaves an accurate record. | P0 |
| FR-HIST-02 | `smarttrash history` lists sessions. `history show <id>` shows items. | P0 |
| FR-HIST-03 | `smarttrash undo [<id>]` restores trash-mode items from the given (default: latest) session. If the original path exists again (e.g. after `npm install`), prompt: skip / restore with suffix / replace (replace sends the current one to Trash). | P0 |
| FR-HIST-04 | `smarttrash purge [--older-than 168h] [<id>]` permanently deletes **only items SmartTrash put in the Trash**, verified against the journal (path + identity). Other Trash contents are never touched. | P1 |
| FR-HIST-05 | Journal retention configurable (default 90 days). Journals are pruned automatically. | P1 |
| FR-HIST-06 | Linux restore also removes the matching `.trashinfo`. Windows restore uses the Recycle Bin restore verb. | P0 |

---

### 7.11 Configuration

| ID | Requirement | Priority |
|----|-------------|----------|
| FR-CONF-01 | TOML config at `os.UserConfigDir()/smarttrash/config.toml`: macOS `~/Library/Application Support/smarttrash/`, Linux `$XDG_CONFIG_HOME/smarttrash/` (`~/.config/smarttrash/`), Windows `%APPDATA%\smarttrash\`. Override with `--config` or `SMARTTRASH_CONFIG`. | P0 |
| FR-CONF-02 | State (journals, logs) at macOS `~/Library/Application Support/smarttrash/state/`, Linux `$XDG_STATE_HOME/smarttrash/` (`~/.local/state/smarttrash/`), Windows `%LOCALAPPDATA%\smarttrash\`. | P0 |
| FR-CONF-03 | Schema `version` field with forward migrations. An invalid config yields a precise error (key, line, expected type) and no partial load. | P0 |
| FR-CONF-04 | `smarttrash config path | show | edit | get <key> | set <key> <value>`. `edit` opens `$VISUAL`/`$EDITOR` (Windows fallback: `notepad`) and validates on save. | P1 |
| FR-CONF-05 | Precedence: flags > env (`SMARTTRASH_*`) > config file > built-in defaults. | P0 |

A full example is in [Appendix B](#appendix-b-configuration-reference).

---

### 7.12 Command-Line Interface

```
smarttrash                                  Launch TUI (runs setup on first launch)
smarttrash setup [--defaults] [--reset]     First-run wizard / reconfigure
smarttrash scan  [PATH...] [filters] [--deep] [--json]
smarttrash clean [PATH...] [filters] [--dry-run]      (interactive only: asks before every deletion)
smarttrash history [list | show <id>]
smarttrash undo  [<id>]
smarttrash purge [<id>] [--older-than <dur>]
smarttrash rules [list | show <id> | test <path>]
smarttrash protect [list | add <path> | remove <path> | check <path>]
smarttrash doctor
smarttrash config [path | show | edit | get <key> | set <key> <value>]
smarttrash completion [bash | zsh | fish | powershell]
smarttrash version
```

**Filters (scan/clean):** `--scope project|roots|home|system`, `--category js,python,…`, `--rule <id>`, `--risk safe|moderate|caution`, `--min-size 100MB`, `--older-than 30d`, `--global-caches`, `--exclude <glob>`.

**Global flags:** `--config <path>`, `--no-color`, `--plain`, `-v/--verbose`, `--log-file <path>`, `--allow-elevated`.

| ID | Requirement | Priority |
|----|-------------|----------|
| FR-CLI-01 | Cobra-based command tree with the commands above and shell completions. | P0 |
| FR-CLI-02 | **Nothing is ever deleted non-interactively.** There is no `--yes`. Without a TTY, `clean` exits with code 4 and points to `--dry-run` / `scan --json`. | P0 |
| FR-CLI-03 | Non-TTY detection: when stdout is not a TTY, never launch the TUI; print structured or plain output. | P0 |
| FR-CLI-04 | Exit codes: `0` success, `1` runtime error, `2` usage/config error, `3` partial failure (some items failed), `4` safety refusal (consent missing, elevated without flag, read-only mode). | P0 |
| FR-CLI-05 | `doctor` checks: OS verification, privilege, Full Disk Access (macOS), Long Paths (Windows), config validity, trash availability per volume, Recycle Bin quotas, git presence, terminal capabilities, unreadable-folder hotspots. Each check prints a remedy. | P1 |

---

### 7.13 Reporting

| ID | Requirement | Priority |
|----|-------------|----------|
| FR-REP-01 | `scan --json` emits a stable, versioned schema (below). | P0 |
| FR-REP-02 | `--csv` and `--md` exports. `--md` is suitable for pasting into issues and PRs. | P1 |
| FR-REP-03 | Clean summary in the same formats when `--json`/`--md` is given. | P1 |

```json
{
  "schema": "smarttrash.scan/v1",
  "tool_version": "1.0.0",
  "catalog_version": "2026.12.1",
  "system": { "os": "linux", "distro": "ubuntu", "version": "24.04", "arch": "amd64" },
  "scope": { "kind": "roots", "paths": ["/home/dev/code"] },
  "started_at": "2026-12-25T10:00:00Z",
  "duration_ms": 8421,
  "totals": { "items": 142, "apparent_bytes": 41231000000, "reclaimable_bytes": 38400000000 },
  "errors": { "unreadable_dirs": 3 },
  "items": [
    {
      "path": "/home/dev/code/shop-frontend/node_modules",
      "rule_id": "node-modules",
      "category": "javascript",
      "risk": "moderate",
      "project": "/home/dev/code/shop-frontend",
      "project_last_activity": "2026-09-22T14:03:11Z",
      "stale": true,
      "files": 48211,
      "apparent_bytes": 1932735283,
      "reclaimable_bytes": 1932735283,
      "regenerate": "npm/pnpm/yarn/bun install"
    }
  ]
}
```

### 7.14 Deep Scan

A deep scan answers "where did my disk go?" as well as "what junk can I delete?".

| ID | Requirement | Priority |
|----|-------------|----------|
| FR-DEEP-01 | Available as dashboard item 4 (*Deep scan · entire system*, needs the typed `scan system` consent) and as `--deep` on any scope. | P0 |
| FR-DEEP-02 | **OS & app caches** (cleanable): macOS `~/Library/Caches/*` (except `com.apple.*`), `~/Library/Logs`, iOS software updates; Linux `~/.cache/*` (known children), `/tmp` files older than 7 days owned by the user; Windows `%TEMP%` (> 7 days), `INetCache`, crash dumps, WER reports, thumbnail cache. | P0 |
| FR-DEEP-03 | **Browser caches** (cleanable): Chrome, Edge, Brave, Firefox, Safari cache folders only (never profiles, cookies, history or passwords). | P0 |
| FR-DEEP-04 | **System-managed storage** (view-only, with advice): macOS system caches, iOS device backups, simulators; Linux package caches, journal, snaps, Docker; Windows system temp. | P0 |
| FR-DEEP-05 | **High-storage report** (view-only): folders ≥ `large_folder_size` (500 MB) reported at the deepest meaningful level (residual-based, so parents only show what is not already listed); files ≥ `large_file_size` (1 GB); heavy app data under `~/Library/Application Support` / `%APPDATA%` and heavy hidden folders in home (≥ 500 MB). | P0 |
| FR-DEEP-06 | View-only sizes never overlap cleanable items or each other. A view-only folder reports only its remainder and notes "N in total; M inside is listed separately"; if the remainder is below its threshold it is dropped. | P0 |
| FR-DEEP-07 | Mount points, volume roots, anchors (home, Desktop, Documents…) and macOS bundles (`.app`, `.photoslibrary`, …) are never reported as large folders. | P0 |

### 7.15 Animated UI

| ID | Requirement | Priority |
|----|-------------|----------|
| FR-ANIM-01 | 24 fps animation loop. Animations: gradient shimmer logo reveal, tagline sweep, braille spinner, comet progress bar during scans, eased counters (folders, files, bytes, reclaimable), size bars that grow in with a per-row stagger, pulsing cursor and confirmation borders, slide-in "recent finds", typewriter cleaning log, count-up "freed" total with twinkling sparkles, screen transitions. | P0 |
| FR-ANIM-02 | Animation never delays input or work: the scan and cleaning run in goroutines; frames only re-render state. | P0 |
| FR-ANIM-03 | Off with `--no-anim`, `general.animations = false`, `NO_COLOR`, or `TERM=dumb`. With animations off every value is shown at its final state immediately. | P0 |

### 7.16 Web UI

`smarttrash web [--port N] [--no-open] [--no-login]` serves a browser interface from the same binary. It uses the same `app.Env`, the same guard, rules, scanner, cleaner and journal as the TUI, so behaviour cannot drift between the two interfaces.

| ID | Requirement | Priority |
|----|-------------|----------|
| FR-WEB-01 | Views: **Scan** (this folder with an editable path, workspace, home, deep scan), **Scanning** (live counters, current path, recent finds, stop), **Results** (sticky selection summary, squarified two-level treemap, per-ecosystem bars, grouped list with tri-state group checkboxes, filters, sort, search, details panel), **History** (sessions, items, undo, purge) and **Settings** (everything the setup wizard configures). First run opens Settings with a welcome summary. | P0 |
| FR-WEB-02 | The confirmation rules match the TUI (R1): a per-item *Remove / Skip / Yes to all / Stop* card with keyboard shortcuts `Y N A Esc`. Caution items are always confirmed on their own. Batch mode asks once and requires a typed `delete` for permanent mode or ≥ 10 GB. Each confirmed item is one `POST /api/clean/item`, so the server never removes more than the user just approved. | P0 |
| FR-WEB-03 | Typed confirmations (`scan system`, `delete`, `purge`) are validated by the server, not only by the page. | P0 |
| FR-WEB-04 | Cleanups reference items by scan ID and item ID. Paths sent by the client are never deleted, and a stale scan ID is rejected. View-only items are rejected. Read-only mode rejects cleanups. Only one scan or cleanup runs at a time. | P0 |
| FR-WEB-05 | **Transport security:** the server binds to `127.0.0.1` only. A 256-bit token per run is passed in the URL fragment and required as the `X-SmartTrash-Token` header on every API call, compared in constant time. The `Host` header must be the loopback address with the server's port (DNS-rebinding defence). Non-GET requests need a same-origin `Origin` and `Content-Type: application/json`, with bodies capped at 1 MB. | P0 |
| FR-WEB-06 | **Content security:** a strict CSP (`default-src 'none'`, self-only scripts and styles, no inline code, `frame-ancestors 'none'`), `nosniff`, `X-Frame-Options: DENY`, `no-store` caching and `no-referrer`. File names are rendered only as text nodes. All assets are embedded with `go:embed`, and nothing is loaded from the network. | P0 |
| FR-WEB-07 | Visual language matches the TUI: risk colours (safe, moderate, caution, view-only hatched), animated counters and bars, a light, dark or system theme (stored per browser), and reduced motion respected. No emoji (R13). | P1 |
| FR-WEB-08 | `Ctrl+C` stops the server. A running scan is cancelled, and an open cleanup journal is closed with pending items recorded as skipped. | P0 |
| FR-WEB-09 | **Sign-in (R14).** `GET /api/auth/status`, `POST /api/auth/login` and `POST /api/auth/logout` need only the link token; every other endpoint also needs the `X-SmartTrash-Session` header when sign-in is on. Session IDs are random, stored only as SHA-256 hashes, capped at 16, and end on idle timeout, absolute timeout, sign-out or server stop. Failed attempts return `attempts_left`; lockout returns 429 with `retry_after`. | P0 |
| FR-WEB-10 | **High-risk challenge (R15).** `POST /api/clean/unlock` checks the password (counting toward lockout) and returns a single-use challenge with the question, the item's name, a 5-minute expiry and 3 tries. `POST /api/clean/item` for a caution item must carry the challenge, the typed name and the answer; it is validated and consumed under the same lock that claims the item. A wrong answer returns a new question; running out of tries or time requires the password again. | P0 |
| FR-WEB-11 | `GET /api/disks` reports total and free space per real volume (pseudo, network and tiny volumes skipped, duplicates merged) for the overview. Exports are generated in the page; CSV cells that start with `=`, `+`, `-`, `@`, a tab or a carriage return are escaped against formula injection. | P1 |
| FR-WEB-12 | `GET /api/info` includes the author (`itsavik`), the developer site (`https://itsavik.com`), the repository and the sign-in state, so the page can show the credit and the right screen. | P2 |

---

## 8. Non-Functional Requirements

| Area | Requirement |
|---|---|
| **Performance** | Scan a home directory of ~2M entries on NVMe SSD in ≤ 60 s cold / ≤ 15 s warm. First result ≤ 1 s. TUI input latency ≤ 50 ms with 50k candidates. Same-volume trash is O(1) per item (rename). |
| **Memory** | ≤ 250 MB RSS during a 2M-entry scan. Store only candidates and aggregate counters, not every file. |
| **Startup** | ≤ 100 ms to first frame. Binary ≤ 20 MB. |
| **Portability** | `CGO_ENABLED=0` for all targets: darwin/linux/windows × amd64/arm64. Per-OS code via build tags (`_darwin.go`, `_linux.go`, `_windows.go`, `_other.go`). |
| **Privacy** | **No network access and no telemetry.** External processes are limited to `git` (read-only queries), path-discovery commands (`go env`, `brew --cache`, …) with timeouts, and opt-in native clean commands. All are argv-exec, never a shell. |
| **Reliability** | No panics reach the user (recover at the top level, then log and exit `1`). Crash-safe journal. Graceful `SIGINT`/`SIGTERM`/`CTRL_C_EVENT` handling. |
| **Security** | Config/state files `0600`/`0700`. No elevation prompts. Release artifacts signed (cosign), with checksums and an SBOM. `govulncheck` in CI. |
| **Accessibility** | `NO_COLOR`, high-contrast theme, text risk labels, `--plain` mode, full keyboard operation. |
| **Observability** | Structured logs (`log/slog`, JSON) in the state dir, rotated at 10 MB × 5. `-v` mirrors logs to stderr. |
| **Maintainability** | Rules are data (embedded TOML). Platform code is isolated behind interfaces. `golangci-lint` clean. Public behavior is documented in `docs/`. |
| **i18n** | English only in v1. User-facing strings are centralized for later translation. |

---

## 9. Technical Architecture

### 9.1 High-Level Flow

```mermaid
flowchart TD
    CLI[cmd/smarttrash · cobra] --> CFG[config]
    CLI --> PLAT[platform · OS detection]
    PLAT --> SAFE[safety · Guard + protection tables]
    CFG --> SAFE
    CFG --> RULES[rules · catalog + custom]
    PLAT --> RULES
    SAFE --> SCAN[scanner · concurrent walker]
    RULES --> SCAN
    SCAN --> SIZE[sizer · hardlink-aware]
    SCAN --> GIT[gitinfo · tracked/ignored]
    SIZE --> TUI[tui · Bubble Tea]
    GIT --> TUI
    SCAN --> REP[report · json/csv/md]
    TUI --> CLEAN[cleaner · orchestrator]
    CLEAN --> SAFE
    CLEAN --> TRASH[trash · darwin/linux/windows]
    CLEAN --> RM[remover · permanent]
    CLEAN --> NAT[native · argv exec]
    CLEAN --> HIST[history · JSONL journal]
```

### 9.2 Repository Layout

```
smarttrash/
├── cmd/smarttrash/            # main.go: wiring only
├── internal/
│   ├── cli/                   # cobra commands, flags, exit codes
│   ├── platform/              # SystemInfo, volumes, privilege, toolchains
│   │   ├── platform_darwin.go
│   │   ├── platform_linux.go
│   │   ├── platform_windows.go
│   │   └── platform_other.go  # read-only mode
│   ├── safety/                # Guard, canonicalize, protection tables per OS
│   ├── rules/                 # model, loader, validator, matcher
│   │   └── builtin.toml       # embedded catalog
│   ├── scanner/               # walker, fs-type filters, pruning
│   ├── sizer/                 # apparent/allocated/reclaimable, inode dedupe
│   ├── gitinfo/               # git ls-files / check-ignore, go-git fallback
│   ├── cleaner/               # orchestrator, revalidation, strategies
│   │   ├── trash/             # trash_darwin.go, trash_linux.go, trash_windows.go
│   │   ├── remover/           # safe permanent delete
│   │   └── native/            # native command runner
│   ├── history/               # journal, undo, purge
│   ├── config/                # load/save/migrate/validate
│   ├── report/                # json/csv/md
│   └── tui/                   # models: setup, dashboard, scan, results, review, progress, summary
├── testdata/fixtures/         # synthetic project trees per ecosystem
├── docs/
└── .goreleaser.yaml
```

### 9.3 Core Interfaces

```go
type Platform interface {
    Info() SystemInfo
    Mode() Mode                       // ModeFull | ModeReadOnly
    ProtectedPaths() []ProtectedPath  // built-in table for this OS, resolved
    Volumes(ctx context.Context) ([]Volume, error)
    Root() string                     // injectable root prefix for tests
}

type Guard interface {
    CheckScannable(path string) Verdict
    CheckDeletable(path string) Verdict
    Explain(path string) Explanation  // for `protect check`
}

type Matcher interface {
    Match(dir string, entry fs.DirEntry) (*Rule, Evidence, bool)
    GlobalTargets(info SystemInfo) []GlobalTarget
}

type Trasher interface {
    Trash(ctx context.Context, path string) (TrashRecord, error)
    Restore(ctx context.Context, rec TrashRecord, onConflict ConflictPolicy) error
    Purge(ctx context.Context, rec TrashRecord) error
    Available(volume string) bool
}

type Candidate struct {
    Path, Project       string
    Rule                *Rule
    Evidence            Evidence  // markers found, git status
    Identity            FileID    // dev+inode / volume serial+file ID
    Files               int64
    Apparent, Reclaim   int64
    LastActivity        time.Time
    Stale               bool
}
```

### 9.4 Key Dependencies

| Purpose | Library |
|---|---|
| CLI | `github.com/spf13/cobra` |
| TUI | `github.com/charmbracelet/bubbletea`, `bubbles`, `lipgloss` |
| Config | `github.com/pelletier/go-toml/v2` |
| Globs | `github.com/bmatcuk/doublestar/v4` |
| OS syscalls | `golang.org/x/sys/{unix,windows}` |
| Unicode normalization | `golang.org/x/text/unicode/norm` |
| Git fallback | `github.com/go-git/go-git/v5` (index read only) |
| Human sizes | `github.com/dustin/go-humanize` |
| TUI tests | `github.com/charmbracelet/x/exp/teatest` |

Use the latest stable Go release, pinned in `go.mod`. Each dependency is reviewed for license (MIT/BSD/Apache-2.0 only) and maintenance status.

---

## 10. Testing Strategy

| Layer | Approach | Gate |
|---|---|---|
| **Safety guard** | Table-driven tests per OS with an injected `Platform` (root prefix). More than 500 path cases: protected paths, near-misses (`/Systemx`, `/usr2`), case variants, Unicode NFC/NFD, trailing separators, `..`, symlinked parents, junctions, 8.3 names (`C:\PROGRA~1`), `\\?\` and UNC forms, firmlinks. | **100% branch coverage** |
| **Fuzzing** | `go test -fuzz` on `canonicalize` + `CheckDeletable`. Invariant: if a path is allowed, it is not a root, not shallow, and not equal to or an ancestor of any protected path, and it is not inside Tier 0. | Runs in nightly CI |
| **Rules** | Golden tests over `testdata/fixtures/*` (JS app, monorepo, Rust workspace, committed `vendor/`, a `build/` directory with hand-written files, venv without `pyvenv.cfg`, and others), checking expected candidates and expected **non**-candidates. | Required |
| **Scanner** | Synthetic tree generator (symlink loops, unreadable dirs, deep nesting, 1M files) plus benchmarks tracked over time. | Perf budgets in §8 |
| **Cleaner** | Real temp-dir integration tests for trash/permanent/undo/purge per OS. TOCTOU test that swaps a candidate for a symlink between scan and delete. | Required |
| **TUI** | `teatest` golden snapshots for each screen and key interactions. | Required |
| **"Whole system" simulation** | Build a fake OS root (`/System`, `/usr`, `C:\Windows`, home with junk) in a temp dir. Run `clean --scope system --risk moderate --yes` through the real pipeline with `Platform.Root()` pointed at it. Assert that **zero** protected files change. | **Release gate** |
| **CI matrix** | GitHub Actions: `macos-latest` (arm64), `macos-13` (amd64), `ubuntu-latest`, `windows-latest`, plus a WSL2 job and an Alpine container job. | Required |
| **Manual QA** | Pre-release checklist on real machines: macOS (Intel + Apple Silicon), Windows 10/11, Ubuntu, Fedora, Arch, WSL2. | Release sign-off |

---

## 11. Distribution & Release

- **Build:** GoReleaser. Cross-compiled archives for 6 targets, checksums, SBOM (Syft), cosign signatures. macOS notarization (quill). Optional Authenticode signing on Windows.
- **Channels:** GitHub Releases · Homebrew tap · Scoop bucket · winget · `.deb`/`.rpm`/`.apk` (nfpm) · AUR · `go install github.com/<owner>/smarttrash/cmd/smarttrash@latest`.
- **Versioning:** SemVer for the binary. Calendar versioning for the rule catalog (`2026.12.1`). JSON schema versions are independent (`smarttrash.scan/v1`).
- **Updates:** no automatic update checks (no network). The release notes call out new and changed rules.
- **Docs:** README (quick start, GIF demo), `docs/safety.md` (protection model and tables), `docs/rules.md` (catalog and custom rule guide), `docs/cli.md`.

---

## 12. Success Metrics

| Metric | Target |
|---|---|
| Deletions of protected/system paths | **0**, ever (critical) |
| False-positive rate (items users report as "not junk") | < 0.1% of flagged items across fixture corpora and issue reports |
| Time to first clean for a new user (install → setup → clean) | < 3 minutes |
| Scan performance | Meets every §8 budget in the CI benchmark suite |
| Undo success rate for trash-mode sessions | ≥ 99% of items restorable |
| Platform parity | Every P0 feature passes on all 3 OSes before release |

---

## 13. Milestones

| Phase | Scope | Exit criteria |
|---|---|---|
| **M0: Foundations** | Repo scaffold, CI matrix, `platform` detection (3 OS + read-only), `safety` guard + full protection tables, `protect check`, basic `doctor`. | Guard at 100% coverage, fuzzing running, all OS jobs green. |
| **M1: Detection** | Rule model + embedded catalog (project rules), scanner, sizer, git awareness, stale detection, `scan --json`. | Fixture golden tests pass. Scan perf within budget. |
| **M2: Interactive TUI** | Dashboard, scanning, results (grouping, select/deselect, filter, sort), details, review. | teatest snapshots. Usable end to end in dry-run mode. |
| **M3: Cleaning** | Trash backends ×3, permanent remover, revalidation, journal, `undo`, `purge`, Recycle Bin quota check. | TOCTOU and symlink-swap tests pass. Undo round-trip on all OSes. |
| **M4: Setup & Config** | Setup wizard (7 steps), config load/migrate, excludes, `.smarttrashkeep`, custom rules, `config` command. | First-run journey under 3 min in usability test. |
| **M5: Global & System** | Global cache rules, native strategy, home/system scopes, consent flow, volume policies, WSL handling. | Whole-system simulation release gate passes. |
| **M6: Hardening & v1.0** | Perf tuning, `--plain`, docs, packaging on all channels, manual QA. | All P0 complete. Release checklist signed off. |
| **Post-v1** | Scheduled cleans (launchd / systemd timers / Task Scheduler), deeper Docker integration, unused toolchain versions (nvm/pyenv/rustup/simulator runtimes), disk-usage treemap view, scan index cache, mouse support, rule packs, i18n. | — |

---

## 14. Risks & Mitigations

| Risk | Impact | Likelihood | Mitigation |
|---|---|---|---|
| Deleting OS/system files | Critical | Very low | Tiered compiled-in tables, ancestor invariant, min depth, three-point guard, fuzzing, whole-system simulation gate, refusal to run elevated. |
| False positive on generic names (`build/` with hand-written content) | High | Medium | Marker validation, `requires_vcs_ignored`, git-tracked exclusion, `.git`-inside rejection, Trash by default, undo. |
| Symlink/junction traversal deletes outside target | Critical | Low | `Lstat`-only walker and remover, reparse-point detection, parent-only symlink resolution, swap tests. |
| Scan → delete race (TOCTOU) | High | Low | Identity-based revalidation right before each deletion. |
| Windows Recycle Bin silently deletes oversized items permanently | High | Medium | Quota detection plus explicit confirmation (FR-CLEAN-03). |
| Users expect freed space but items sit in Trash | Medium | High | Clear messaging in review and summary, plus the `purge` command for SmartTrash's own items only. |
| Deleting dependencies of a project in active use | Medium | Medium | Stale detection with "active" badge, no pre-selection of moderate items in active projects. |
| Cross-volume trash turns into a slow copy | Medium | Medium | Per-volume trash directories (`.Trashes/<uid>`, `.Trash-$uid`). |
| macOS TCC prompts or Full Disk Access confusion | Medium | Medium | `~/Library` and Containers not walked. Graceful skip. `doctor` guidance. |
| Inflated savings from hardlinks (pnpm) | Low | High | Reclaimable-size accounting with inode deduplication. |
| Cloud-sync propagates deletions to other devices | Medium | Low | Cloud-synced folders skipped by default; placeholders never opened. |
| Whole-system scans are slow | Medium | Medium | Concurrency, pruning, skipping Tier 0/1 and pseudo/network FS, streamed results. |
| Tool path changes (new cache locations in future tool versions) | Low | Medium | Prefer the tool's own path query, versioned catalog, `rules test` for diagnosis. |

---

## 15. Open Questions

1. **macOS "Put Back":** support Finder Put Back through `osascript` (needs Automation permission and is slower) as an optional trash backend?
2. **Default stale threshold:** 14 days proposed. Should it be per-category (e.g. 7 days for build outputs, 30 for dependencies)?
3. **Binary name:** keep `smarttrash`, and suggest a short alias in docs (`strash`)?
4. **Docker:** keep it in v1 as opt-in, or move it to post-v1?
5. **Cloud-synced folders:** offer a per-folder opt-in (some users deliberately keep projects in Dropbox/OneDrive and *want* `node_modules` removed there)?
6. **Gradle wrapper dists:** how do we reliably decide which wrapper versions are "unused"? Scan all projects' `gradle-wrapper.properties` in the roots?

---

## Appendix A: Protected Path Tables

> `~` = current user's home. All entries are canonicalized at startup. Pattern entries apply wherever they occur. The lists below are the v1 baseline. The authoritative source is `internal/safety/tables_*.go`.

### A.1 All Platforms

| Tier | Entries |
|---|---|
| 0 | VCS internals: `.git/`, `.hg/`, `.svn/` (any location) |
| 0 | Secret stores: `~/.ssh`, `~/.gnupg`, `~/.aws`, `~/.azure`, `~/.kube`, `~/.docker`, `~/.password-store`, `~/.config/gcloud`, `~/.config/gh`, `~/.netrc` |
| 0 | SmartTrash config and state directories |
| 1 | Every dot-directory directly under `~` (`~/.cache`, `~/.npm`, `~/.cargo`, `~/.gradle`, `~/.m2`, `~/.vscode`, `~/.cursor`, `~/.nvm`, `~/.pyenv`, `~/.rustup`, `~/.local`, `~/.config`, …) unless added as an explicit scan root |
| 1 | Toolchain homes: `~/go`, `~/miniconda3`, `~/anaconda3`, `~/miniforge3`, `~/sdk`, `~/flutter` |
| 2 | `~` itself, `~/Desktop`, `~/Documents`, `~/Downloads`, `~/Pictures`, `~/Music`, `~/Videos`/`~/Movies`, `~/Public`, every configured scan root, every git work-tree root, every mount point |

### A.2 macOS

| Tier | Entries |
|---|---|
| 0 | `/System` (except firmlink-mapped Data paths), `/bin`, `/sbin`, `/usr`, `/opt`, `/Library`, `/Applications`, `/cores`, `/dev`, `/private/etc`, `/private/var/db`, `/private/var/root`, `/private/var/vm`, `/private/var/log` |
| 0 | `~/Applications`, `~/Library/Containers`, `~/Library/Group Containers`, `~/Library/Mobile Documents` (iCloud), `~/Library/CloudStorage`, `~/Library/Keychains`, `~/Library/Mail`, `~/Library/Messages`, `~/Library/Safari` |
| 0 | Patterns: `.Spotlight-V100`, `.fseventsd`, `.DocumentRevisions-V100`, `.TemporaryItems`, `.Trashes` (except journal-verified purge), `Backups.backupdb`, `*.backupbundle`, `/Volumes/com.apple.TimeMachine.localsnapshots` |
| 0 | Other users' homes (`/Users/<other>`) |
| 1 | `~/Library` (only built-in cache paths, e.g. `Caches/<tool>`, `Developer/Xcode/DerivedData`, `Logs/DiagnosticReports`), `/private` (only `$TMPDIR` stale-file rule and `/private/var/tmp/_bazel_$USER`), `~/.Trash` (journal-verified purge only) |
| 2 | `/`, `/Users`, `/Users/Shared`, `/Volumes`, `/Volumes/*` |

### A.3 Linux

| Tier | Entries |
|---|---|
| 0 | `/bin`, `/boot`, `/dev`, `/etc`, `/lib`, `/lib32`, `/lib64`, `/libx32`, `/lost+found`, `/opt`, `/proc`, `/root`, `/run`, `/sbin`, `/srv`, `/sys`, `/usr`, `/var`, `/snap`, `/nix`, `/gnu`, `/ostree`, `/sysroot`, `/efi` |
| 0 | Other users' homes (`/home/<other>`) |
| 0 | `~/snap`, `~/.var/app` (Flatpak app data), `~/.local/share/keyrings` |
| 1 | `/tmp` (only stale user-owned temp rule), `~/.local/share/Trash` (journal-verified purge only) |
| 2 | `/`, `/home`, `/mnt`, `/mnt/*`, `/media`, `/media/*` |
| WSL | `/mnt/<drive>/` gets the Windows table (A.4) mapped onto it when Windows drives are included. |

### A.4 Windows

`%X%` values are resolved through Known Folder APIs, not environment variables.

| Tier | Entries |
|---|---|
| 0 | `%SystemRoot%` (`C:\Windows`, including `System32`, `SysWOW64`, `WinSxS`), `%ProgramFiles%`, `%ProgramFiles(x86)%`, `%ProgramW6432%`, `%ProgramData%` |
| 0 | `C:\$Recycle.Bin` (except journal-verified purge), `C:\System Volume Information`, `C:\Recovery`, `C:\Boot`, `C:\EFI`, `C:\$WinREAgent`, `C:\$Windows.~BT`, `C:\$Windows.~WS`, `C:\Windows.old`, `C:\PerfLogs`, `C:\Config.Msi`, `C:\Documents and Settings` |
| 0 | `C:\Users\Default`, `C:\Users\Public`, `C:\Users\All Users`, other users' profiles |
| 0 | Files at any drive root: `pagefile.sys`, `hiberfil.sys`, `swapfile.sys`, `DumpStack.log*`, `bootmgr`, `BOOTNXT` |
| 0 | `%USERPROFILE%\NTUSER.DAT*`, `%USERPROFILE%\ntuser.*`, OneDrive root (unless cloud opt-in) |
| 1 | `%APPDATA%` (Roaming), `%LOCALAPPDATA%` (only built-in cache paths and the `%TEMP%` stale rule), `%USERPROFILE%\scoop` |
| 2 | Every drive root (`C:\`, `D:\`, …), `C:\Users`, `%USERPROFILE%` |

---

## Appendix B: Configuration Reference

```toml
# ~/.config/smarttrash/config.toml  (path varies by OS; see FR-CONF-01)
version = 1

[general]
default_scope      = "roots"     # project | roots | home | system
delete_mode        = "trash"     # trash | permanent
stale_days         = 14          # projects active within N days are not pre-selected
min_size           = "1MB"       # hide items smaller than this
confirm_threshold  = "10GB"      # typed confirmation at or above this selection size
workers            = 0           # 0 = auto (max(4, 2×NumCPU), cap 64)
theme              = "auto"      # auto | dark | light | high-contrast
history_days       = 90

[scope]
roots                    = ["~/code", "~/work"]
exclude                  = ["~/code/client-secret-project", "**/fixtures/**"]
max_depth                = 0      # 0 = unlimited
one_file_system          = true
include_removable        = false
include_network          = false
include_cloud_synced     = false
include_wsl_windows      = false  # Linux under WSL only
global_caches_with_roots = false

[permissions]
system_scan            = false
system_scan_granted_at = ""       # set by the setup wizard on consent
native_commands        = false    # allow e.g. `pnpm store prune`, `go clean -modcache`

[categories]
enabled = [
  "javascript", "python", "go", "rust", "jvm", "android", "dotnet", "apple",
  "flutter", "ruby", "php", "elixir", "haskell", "zig", "cpp", "infra",
  "game-engines", "global-caches", "os-junk",
]

[rules]
disabled = ["xcode-archives", "maven-repository"]

[[rules.custom]]
id          = "acme-codegen"
name        = "ACME generated client"
category    = "custom"
kind        = "dir"
names       = [".acme-gen"]
markers_any = ["acme.yaml"]
risk        = "safe"
regenerate  = "acme generate"

[protect]
paths = ["~/code/do-not-touch", "D:\\Archive"]   # always added, any tier → treated as Tier 0
```

---

## Appendix C: Glossary

| Term | Meaning |
|---|---|
| **Candidate** | A path matched by a rule that passed validation and the safety guard, eligible for selection. |
| **Marker** | A file whose presence confirms a match's context (e.g. `package.json` next to `node_modules`). |
| **Tier 0 / 1 / 2** | Forbidden / Restricted / Anchor protection levels (§7.3.1). |
| **Stale** | A project with no activity within `stale_days`. |
| **Reclaimable size** | Bytes actually freed by deletion, excluding hardlinked data shared outside the selection. |
| **Revalidation** | Re-checking guard, identity, and markers right before deleting an item. |
| **Journal** | Append-only per-session record of every cleaning operation, used for undo and purge. |
| **Read-only mode** | Scan/report only. Used when the OS is unsupported or cannot be verified. |
| **Native strategy** | Cleaning a global cache by running the owning tool's own clean command. |
