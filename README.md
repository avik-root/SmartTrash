<a id="readme-top"></a>

<div align="center">

<a href="https://github.com/avik-root/SmartTrash">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/assets/banner-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset=".github/assets/banner-light.svg">
    <img alt="SmartTrash: the safety-first disk cleaner for developers" src=".github/assets/banner-dark.svg" width="100%">
  </picture>
</a>

<br>

[![Release](https://img.shields.io/github/v/release/avik-root/SmartTrash?style=for-the-badge&label=Release&labelColor=0b0c10&color=a9b1ff)](https://github.com/avik-root/SmartTrash/releases/latest)
[![Go version](https://img.shields.io/github/go-mod/go-version/avik-root/SmartTrash?style=for-the-badge&logo=go&logoColor=white&label=Go&labelColor=0b0c10&color=a9b1ff)](go.mod)
[![Platforms](https://img.shields.io/badge/macOS%20%C2%B7%20Linux%20%C2%B7%20Windows-supported-8ccff2?style=for-the-badge&labelColor=0b0c10)](#platform-guides)
[![License](https://img.shields.io/github/license/avik-root/SmartTrash?style=for-the-badge&labelColor=0b0c10&color=7fdcb9)](LICENSE)
[![Telemetry](https://img.shields.io/badge/telemetry-none-f2f3f5?style=for-the-badge&labelColor=0b0c10)](#safety-model)

[![Stars](https://img.shields.io/github/stars/avik-root/SmartTrash?style=flat-square&logo=github&labelColor=0b0c10&color=a9b1ff)](https://github.com/avik-root/SmartTrash/stargazers)
[![Last commit](https://img.shields.io/github/last-commit/avik-root/SmartTrash?style=flat-square&labelColor=0b0c10&color=8ccff2)](https://github.com/avik-root/SmartTrash/commits/main)
[![Code size](https://img.shields.io/github/languages/code-size/avik-root/SmartTrash?style=flat-square&labelColor=0b0c10&color=b9b2f7)](https://github.com/avik-root/SmartTrash)
[![CGO](https://img.shields.io/badge/CGO-not%20required-b9b2f7?style=flat-square&labelColor=0b0c10)](#development)
[![Built by itsavik](https://img.shields.io/badge/built%20by-itsavik-f2f3f5?style=flat-square&labelColor=0b0c10)](https://itsavik.com)

**Find the gigabytes your builds left behind. Remove them only after you say yes.**

[Quick start](#quick-start) · [Platform guides](#platform-guides) · [Usage](#usage) · [Safety model](#safety-model) · [Architecture](#architecture) · [Website](#website)

</div>

<br>

<p align="center">
  <img src=".github/assets/demo.svg" width="100%" alt="A terminal session. smarttrash scan ~/code lists seven rebuildable folders, 9.0 GB in total, and deletes nothing. smarttrash protect check ~/.ssh reports that the folder is protected: credentials and keys.">
</p>

SmartTrash is a disk cleaner for developer machines, with a terminal UI, a local web UI and a scriptable CLI in one Go binary for macOS, Linux and Windows. It finds disk usage that can be regenerated, such as dependency folders, build outputs, virtual environments, toolchain caches and OS and browser caches. For each item it shows what the item is, why it matched and how to rebuild it.

> [!IMPORTANT]
> Nothing is removed until you confirm it. By default, removed items go to the system Trash or Recycle Bin, so you can undo the removal. High-risk items also need your account password, their typed name and a math check.

## Why SmartTrash

<table>
  <tr>
    <td width="33%" valign="top">
      <img src=".github/assets/icons/evidence.svg" width="44" height="44" alt=""><br>
      <b>Allowlist, not denylist</b><br>
      <sub>It offers only folders that match a rule backed by evidence on disk. For example, <code>node_modules</code> must have a <code>package.json</code> next to it.</sub>
    </td>
    <td width="33%" valign="top">
      <img src=".github/assets/icons/shield.svg" width="44" height="44" alt=""><br>
      <b>Fail closed</b><br>
      <sub>It identifies the OS first and has the protected system paths built in. On a system it cannot verify, it runs read-only.</sub>
    </td>
    <td width="33%" valign="top">
      <img src=".github/assets/icons/consent.svg" width="44" height="44" alt=""><br>
      <b>Explicit consent</b><br>
      <sub>You confirm every removal. High-risk items need three checks, and scanning the whole system needs a one-time typed grant.</sub>
    </td>
  </tr>
  <tr>
    <td width="33%" valign="top">
      <img src=".github/assets/icons/undo.svg" width="44" height="44" alt=""><br>
      <b>Reversible by default</b><br>
      <sub>Removed items go to the Trash or Recycle Bin. Every session is recorded in a journal, so you can undo it or purge it later.</sub>
    </td>
    <td width="33%" valign="top">
      <img src=".github/assets/icons/interfaces.svg" width="44" height="44" alt=""><br>
      <b>Three interfaces</b><br>
      <sub>A keyboard-driven terminal UI, a local web UI with a treemap, and a CLI with JSON output. All three use the same safety rules.</sub>
    </td>
    <td width="33%" valign="top">
      <img src=".github/assets/icons/offline.svg" width="44" height="44" alt=""><br>
      <b>Self-contained</b><br>
      <sub>One static binary, built without CGO. It makes no network requests and sends no telemetry.</sub>
    </td>
  </tr>
</table>

### How it decides

```mermaid
flowchart LR
    A([Scan a folder]) --> B{Matches a rule<br/>with evidence?}
    B -- no --> N[Never shown]
    B -- yes --> C{Safety guard:<br/>protected or<br/>git-tracked?}
    C -- blocked --> N
    C -- allowed --> D[You review it:<br/>size, risk,<br/>rebuild command]
    D --> E{You confirm?}
    E -- no --> S[Left in place]
    E -- yes --> F{Revalidate:<br/>same file,<br/>still junk?}
    F -- changed --> S
    F -- yes --> T[(Trash or Recycle Bin<br/>plus a journal entry for undo)]
    classDef stop fill:#f39aae22,stroke:#f39aae
    classDef go fill:#7fdcb922,stroke:#7fdcb9
    class N,S stop
    class T go
```

## Quick start

**Download a prebuilt binary.** Every [release](https://github.com/avik-root/SmartTrash/releases/latest) has archives for macOS, Linux and Windows on amd64 and arm64, with a `checksums.txt` file. On macOS and Linux:

```sh
VERSION=$(curl -fsSL https://api.github.com/repos/avik-root/SmartTrash/releases/latest | sed -n 's/.*"tag_name": *"v\([^"]*\)".*/\1/p')
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m); case "$ARCH" in x86_64) ARCH=amd64 ;; aarch64) ARCH=arm64 ;; esac
curl -fL "https://github.com/avik-root/SmartTrash/releases/download/v${VERSION}/smarttrash_${VERSION}_${OS}_${ARCH}.tar.gz" | tar -xzf - smarttrash
mkdir -p ~/.local/bin && mv smarttrash ~/.local/bin/
```

The release notes have the Windows steps. **Or build from source** with Go 1.27.4 or later:

```sh
git clone https://github.com/avik-root/SmartTrash.git && cd SmartTrash
go build -o ~/.local/bin/smarttrash ./cmd/smarttrash    # Windows: see the Windows guide
```

Then run it:

```sh
smarttrash                  # terminal UI; the setup wizard runs on first launch
smarttrash web              # local web UI in your browser
smarttrash scan ~/code      # report only; deletes nothing
```

> [!TIP]
> Not sure about a folder? `smarttrash rules test PATH` shows which rule matches it and how to rebuild it. `smarttrash protect check PATH` explains why a path can never be deleted.

| | Terminal UI | Web UI | CLI |
|---|---|---|---|
| **Start with** | `smarttrash` | `smarttrash web` | `smarttrash scan`, `clean`, `history`, … |
| **Best for** | Fast, keyboard-driven cleanup | Exploring with a treemap and charts | Reports, scripts and `--json` output |
| **Removes items** | After per-item confirmation | After per-item confirmation, behind sign-in | Only with `clean`, and only in an interactive terminal |

## Platform guides

<p align="center">
  <a href="#macos-guide"><img alt="macOS guide" src="https://img.shields.io/badge/macOS-guide-a9b1ff?style=for-the-badge&logo=apple&logoColor=white&labelColor=0b0c10"></a>
  <a href="#linux-guide"><img alt="Linux guide" src="https://img.shields.io/badge/Linux-guide-8ccff2?style=for-the-badge&logo=linux&logoColor=white&labelColor=0b0c10"></a>
  <a href="#windows-guide"><img alt="Windows guide" src="https://img.shields.io/badge/Windows-guide-7fdcb9?style=for-the-badge&labelColor=0b0c10"></a>
</p>

Each guide covers installing Go, building and installing SmartTrash, using it on that OS, and updating or uninstalling it. If you would rather not install Go, download a prebuilt binary from [Releases](https://github.com/avik-root/SmartTrash/releases/latest) and skip to step 2's `PATH` setup. Either way, the binary has no runtime dependencies.

| | macOS | Linux | Windows |
|---|---|---|---|
| Operating system | A release supported by Go 1.27 | Any distribution with `/etc/os-release` | Windows 10 or 11 |
| CPU | Apple silicon (arm64) or Intel (amd64) | amd64 or arm64 | amd64 or arm64 |
| Go (build only) | 1.27.4 or later | 1.27.4 or later | 1.27.4 or later |
| Git | Recommended | Recommended | Recommended |
| Terminal | Terminal, iTerm2 or similar | Any terminal emulator | Windows Terminal recommended |

- **Go.** The minimum version comes from the `go` line in `go.mod`. Go 1.21 and later can fetch a newer toolchain by itself. If your Go is older than 1.27.4, set `GOTOOLCHAIN=auto` when building and Go downloads the required version. OS support for each Go release is listed at [go.dev/wiki/MinimumRequirements](https://go.dev/wiki/MinimumRequirements).
- **Git.** It is used to clone the repository. At runtime, SmartTrash uses it to check whether generic folders such as `build/` and `dist/` are git-ignored. Without Git, those folders are rated *caution*.
- **Terminal.** The terminal UI needs at least 60×18 cells.
- **Linux.** If neither `/etc/os-release` nor `/usr/lib/os-release` can be read, SmartTrash cannot verify the system and runs read-only.

### macOS guide

#### 1. Install Go on macOS

Use either Homebrew or the official installer.

**Homebrew**

```sh
brew install go
```

**Official installer**

1. Run `uname -m` to find your CPU: `arm64` is Apple silicon, `x86_64` is Intel.
2. From [go.dev/dl](https://go.dev/dl/), download `go1.27.4.darwin-arm64.pkg` (Apple silicon) or `go1.27.4.darwin-amd64.pkg` (Intel), or a newer release.
3. Open the package and follow the installer. It installs Go to `/usr/local/go` and adds `/usr/local/go/bin` to `PATH` for new terminal windows.

Open a new terminal window and check:

```sh
go version          # go version go1.27.4 darwin/arm64, or newer
git --version
```

Git comes with the Xcode Command Line Tools. If `git --version` offers to install them, accept, or run `xcode-select --install`. `brew install git` also works.

#### 2. Build and install SmartTrash on macOS

```sh
git clone https://github.com/avik-root/SmartTrash.git
cd SmartTrash
mkdir -p ~/.local/bin
go build -o ~/.local/bin/smarttrash ./cmd/smarttrash
```

macOS does not put `~/.local/bin` on `PATH` by default. zsh is the default shell, so add it in `~/.zshrc`:

```sh
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
```

Verify the install:

```sh
smarttrash version
smarttrash doctor   # platform, permission and configuration checks
```

> [!NOTE]
> Gatekeeper does not block a binary you build yourself, because it is not quarantined. A binary copied from elsewhere (downloaded or AirDropped) is quarantined. Clear the flag before you run it: `xattr -d com.apple.quarantine ~/.local/bin/smarttrash`.

#### 3. Use SmartTrash on macOS

```sh
smarttrash                # terminal UI; the setup wizard runs on first launch
smarttrash web            # web UI in your default browser
smarttrash scan ~/code    # report only; deletes nothing
```

- **Full Disk Access (optional).** macOS hides some folders from apps without this permission, and a deep scan skips them. To include them:
  1. Open System Settings › Privacy & Security › Full Disk Access.
  2. Turn it on for your terminal app (Terminal, iTerm2 and so on).
  3. Restart the terminal.

  `smarttrash doctor` shows whether it is granted.
- **Where removed items go.** Items are moved by rename to `~/.Trash`, or to the drive's `.Trashes` folder on external volumes. `smarttrash undo` puts them back at their original paths. Emptying the Trash, or running `smarttrash purge`, deletes them for good.
- **Reveal** (`o` in the terminal UI, the Reveal button in the web UI) selects the item in Finder.
- **Files.** Settings are in `~/Library/Application Support/smarttrash/config.toml`, and history is in `~/Library/Application Support/smarttrash/state/`.

<details>
<summary><b>What a deep scan adds on macOS, and what is always protected</b></summary>

- Removable after confirmation:
  - per-app folders in `~/Library/Caches`, and `~/Library/Logs`
  - `$TMPDIR` entries untouched for 7 days
  - old iOS software updates
  - Xcode DerivedData, Archives and device support files, and simulator caches
  - CocoaPods, Carthage, SwiftPM and Homebrew download caches
- View only, with advice:
  - iOS simulator devices
  - `/Library/Caches` and `/Library/Updates`, which macOS manages
  - iPhone and iPad backups, which you manage in Finder
- **Always protected.** Examples are `/System`, `/usr`, `/Library`, `/Applications`, `~/Library/Containers`, Mail, Messages, Keychains, iCloud Drive and `~/.Trash` itself. Inside `~/Library`, only known cache folders can be removed.

</details>

#### 4. Update or uninstall on macOS

```sh
# Update: pull, then rebuild over the installed binary
cd SmartTrash && git pull
go build -o ~/.local/bin/smarttrash ./cmd/smarttrash

# Uninstall: remove the binary, then the settings and history
rm ~/.local/bin/smarttrash
rm -rf ~/Library/Application\ Support/smarttrash
```

Items already in the Trash stay there after you uninstall. Without the history, `smarttrash undo` can no longer restore them, so move them back from the Trash in Finder.

### Linux guide

#### 1. Install Go on Linux

**Official release (recommended).** Distribution packages often lag behind the Go version this project needs.

```sh
uname -m                          # x86_64 means amd64, aarch64 means arm64
GO_VERSION=1.27.4                 # or the latest release listed on https://go.dev/dl/
GO_ARCH=amd64                     # or arm64
curl -fLO "https://go.dev/dl/go${GO_VERSION}.linux-${GO_ARCH}.tar.gz"
sudo rm -rf /usr/local/go         # removes any previous Go installed at this location
sudo tar -C /usr/local -xzf "go${GO_VERSION}.linux-${GO_ARCH}.tar.gz"
rm "go${GO_VERSION}.linux-${GO_ARCH}.tar.gz"
echo 'export PATH="$PATH:/usr/local/go/bin"' >> ~/.profile
source ~/.profile
go version
```

Login shells read `~/.profile`. If a new terminal still cannot find `go`, add the same `export` line to `~/.bashrc` or `~/.zshrc`. If `git --version` fails, install Git with your package manager.

**Distribution package**

| Distribution | Command |
|---|---|
| Debian, Ubuntu, Linux Mint | `sudo apt install golang-go git` |
| Fedora, RHEL | `sudo dnf install golang git` |
| Arch, Manjaro | `sudo pacman -S go git` |
| openSUSE | `sudo zypper install go git` |
| Any distribution with snapd | `sudo snap install go --classic` |

If `go version` reports a version older than 1.27.4, put `GOTOOLCHAIN=auto` in front of the build command below, and Go downloads the required toolchain.

#### 2. Build and install SmartTrash on Linux

```sh
git clone https://github.com/avik-root/SmartTrash.git
cd SmartTrash
mkdir -p ~/.local/bin
CGO_ENABLED=0 go build -o ~/.local/bin/smarttrash ./cmd/smarttrash
```

`CGO_ENABLED=0` produces a static binary with no libc dependency. You can copy it to other Linux machines with the same CPU architecture.

On many distributions, including Debian, Ubuntu and Fedora, the default shell profile adds `~/.local/bin` to `PATH` once the folder exists. Start a new login session after creating it, and check with `echo $PATH`. If the folder is missing from `PATH`, add it yourself:

```sh
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc    # zsh: ~/.zshrc
source ~/.bashrc
# fish: fish_add_path ~/.local/bin
```

Verify the install:

```sh
smarttrash version
smarttrash doctor
```

#### 3. Use SmartTrash on Linux

```sh
smarttrash                # terminal UI; the setup wizard runs on first launch
smarttrash web            # web UI in your default browser
smarttrash scan ~/code    # report only; deletes nothing
```

> [!WARNING]
> Run SmartTrash as your normal user, not with `sudo`. It refuses to run as root (exit code `4`) and never needs elevation. For system-owned space, it shows the command for you to run yourself (see the table below).

- **Where removed items go.** Items go to the FreeDesktop.org Trash in `~/.local/share/Trash` (or `$XDG_DATA_HOME/Trash`). They appear in GNOME Files, Dolphin and other file managers, and you can restore them there. On other drives, SmartTrash uses that drive's `.Trash/<uid>` or `.Trash-<uid>` folder. If a location has no usable trash, the item fails with `no trash available for this location`. SmartTrash never silently falls back to permanent deletion. `smarttrash undo` restores items to their original paths.
- **WSL** is detected automatically. Drives under `/mnt/<drive>` get the Windows protections and are skipped unless you include them.
- **Containers.** Inside Docker or Podman, only the container's filesystem is visible.
- **Reveal and browser.** Reveal opens the containing folder with `xdg-open`, and `smarttrash web` opens the browser the same way. Without a desktop session or `xdg-utils`, run `smarttrash web --no-open` and open the printed link yourself.
- **Remote machines.** The web UI listens only on the remote host's loopback, so forward the port over SSH. Use the same port number on both ends, because the server accepts only requests addressed to `127.0.0.1:<port>` or `localhost:<port>`:

  ```sh
  ssh -L 8080:127.0.0.1:8080 user@server    # on your computer
  smarttrash web --port 8080 --no-open      # on the server, inside that SSH session
  ```

  Then open the printed link in your local browser.
- **Files.** Settings are in `~/.config/smarttrash/config.toml` (`$XDG_CONFIG_HOME`), and history is in `~/.local/state/smarttrash/` (`$XDG_STATE_HOME`).

<details>
<summary><b>What a deep scan adds on Linux, and what is always protected</b></summary>

Removable after confirmation:

- per-app folders in `~/.cache` (`$XDG_CACHE_HOME`)
- your own files in `/tmp` untouched for 7 days (X11, systemd, tmux and ssh sockets are skipped)

It also reports this system-managed space, view only, with the command to free it:

| Item | Path | Command to free it |
|---|---|---|
| Package manager cache | `/var/cache/apt/archives`, `/var/cache/pacman/pkg`, `/var/cache/dnf`, `/var/cache/yum`, `/var/cache/zypp/packages` | `sudo apt-get clean`, `sudo pacman -Sc`, `sudo dnf clean all`, `sudo zypper clean` |
| systemd journal | `/var/log/journal` | `sudo journalctl --vacuum-size=200M` |
| Snap revisions | `/var/lib/snapd/snaps` | `sudo snap set system refresh.retain=2`, then remove disabled revisions |
| Docker data | `/var/lib/docker` | `docker system df`, then `docker system prune` |

**Always protected.** Examples are `/etc`, `/usr`, `/var`, `/boot`, `/proc`, `/opt`, `/snap`, `/nix`, `~/snap`, Flatpak app data (`~/.var/app`), keyrings and your Trash folder. In `/tmp`, only your own stale entries can be removed.

</details>

#### 4. Update or uninstall on Linux

```sh
# Update: pull, then rebuild over the installed binary
cd SmartTrash && git pull
CGO_ENABLED=0 go build -o ~/.local/bin/smarttrash ./cmd/smarttrash

# Uninstall: remove the binary, then the settings and history
rm ~/.local/bin/smarttrash
rm -rf ~/.config/smarttrash ~/.local/state/smarttrash
```

If you set `XDG_CONFIG_HOME` or `XDG_STATE_HOME`, remove the `smarttrash` folders there instead.

### Windows guide

The commands below are for PowerShell. Windows Terminal is recommended for full color and Unicode rendering. It is built into Windows 11 and available from the Microsoft Store on Windows 10.

#### 1. Install Go on Windows

Use either winget or the official installer.

**winget**

```powershell
winget install --id GoLang.Go -e
winget install --id Git.Git -e
```

**Official installer**

1. Run `$env:PROCESSOR_ARCHITECTURE` to find your CPU: `AMD64` or `ARM64`.
2. From [go.dev/dl](https://go.dev/dl/), download `go1.27.4.windows-amd64.msi` or `go1.27.4.windows-arm64.msi`, or a newer release.
3. Run the installer. It installs Go to `C:\Program Files\Go` and adds it to `PATH`.
4. If you do not have Git, install it from [git-scm.com](https://git-scm.com/download/win).

Close and reopen the terminal so it picks up the new `PATH`, then check:

```powershell
go version          # go version go1.27.4 windows/amd64, or newer
git --version
```

#### 2. Build and install SmartTrash on Windows

Use a normal terminal, not one opened with "Run as administrator".

```powershell
git clone https://github.com/avik-root/SmartTrash.git
cd SmartTrash
$bin = "$env:LOCALAPPDATA\Programs\smarttrash"
New-Item -ItemType Directory -Force -Path $bin | Out-Null
go build -o "$bin\smarttrash.exe" .\cmd\smarttrash
```

Add that folder to your user `PATH`. Avoid `setx PATH`, which cuts values longer than 1024 characters.

```powershell
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if (($userPath -split ';') -notcontains $bin) {
    [Environment]::SetEnvironmentVariable("Path", "$userPath;$bin", "User")
}
```

Close and reopen the terminal, then verify the install:

```powershell
smarttrash version
smarttrash doctor
```

> [!NOTE]
> A binary you build yourself has no "downloaded from the internet" mark, so SmartScreen does not prompt. If you copy in a downloaded `smarttrash.exe`, run `Unblock-File` on it first.

#### 3. Use SmartTrash on Windows

```powershell
smarttrash                   # terminal UI; the setup wizard runs on first launch
smarttrash web               # web UI in your default browser
smarttrash scan "$HOME\code" # report only; deletes nothing
```

- **Run without administrator rights.** SmartTrash refuses to run elevated (exit code `4`) and never needs elevation.
- **Where removed items go.** Items go to the Recycle Bin through the Windows shell. If an item is too large for the Recycle Bin, Windows asks before deleting it permanently. To restore an item, open the Recycle Bin in Explorer and choose Restore. `smarttrash undo` and `smarttrash purge` do not apply on Windows, because the Recycle Bin does not report where it stored an item.
- **Paths.** Local drive paths (`C:\…`, `D:\…`) are supported. Network paths (`\\server\share`) are not. A drive root such as `D:\` counts as a whole drive, so scanning it needs the deep-scan permission.
- **Reveal** selects the item in Explorer. `smarttrash web` opens your default browser.
- **Files.** Settings are in `%APPDATA%\smarttrash\config.toml`, and history is in `%LOCALAPPDATA%\smarttrash\`.

<details>
<summary><b>What a deep scan adds on Windows, and what is always protected</b></summary>

- Removable after confirmation:
  - `%TEMP%` entries untouched for 7 days
  - under `%LOCALAPPDATA%`: Internet cache, crash dumps, Windows Error Reporting files, and DirectX, NVIDIA and AMD shader caches
  - Chrome, Edge, Brave and Firefox caches (close the browser first). History, passwords and cookies are never touched.
- View only: `C:\Windows\Temp`, `C:\Windows\SoftwareDistribution\Download`, `C:\Windows\Logs\CBS` and `C:\Windows.old`. To clean these, use Settings › System › Storage › Temporary files, or run `cleanmgr` as administrator.
- **Always protected.** Examples are:
  - `C:\Windows`, `Program Files`, `ProgramData`, your OneDrive folder and other users' profiles
  - system items on each drive, such as `$Recycle.Bin`, `System Volume Information` and `pagefile.sys`

  Inside `AppData`, only known cache folders can be removed.

</details>

#### 4. Update or uninstall on Windows

```powershell
# Update: pull, then rebuild over the installed binary
cd SmartTrash; git pull
go build -o "$env:LOCALAPPDATA\Programs\smarttrash\smarttrash.exe" .\cmd\smarttrash

# Uninstall: remove the binary and its PATH entry, then the settings and history
$bin = "$env:LOCALAPPDATA\Programs\smarttrash"
Remove-Item $bin -Recurse -Force
$p = ([Environment]::GetEnvironmentVariable("Path", "User") -split ';' | Where-Object { $_ -and $_ -ne $bin }) -join ';'
[Environment]::SetEnvironmentVariable("Path", $p, "User")
Remove-Item "$env:APPDATA\smarttrash", "$env:LOCALAPPDATA\smarttrash" -Recurse -ErrorAction SilentlyContinue
```

<div align="right"><a href="#readme-top">Back to top</a></div>

## Usage

Commands, keys and the web UI are the same on every OS. The platform guides above cover the differences.

### Interactive terminal UI

```sh
smarttrash
```

The first run opens a short setup wizard. It shows the detected system, loads the protection tables for the OS, and picks the default scan scope (it finds workspace folders automatically). It can also grant whole-system scanning, and it sets your removal preferences. Later runs open straight to the dashboard.

| Keys | Action | Keys | Action |
|---|---|---|---|
| <kbd>↑</kbd> <kbd>↓</kbd> | Move | <kbd>/</kbd> | Filter |
| <kbd>Space</kbd> | Toggle an item or group | <kbd>s</kbd> | Sort |
| <kbd>←</kbd> <kbd>→</kbd> | Collapse or expand | <kbd>Tab</kbd> | Group by project or ecosystem |
| <kbd>a</kbd> <kbd>n</kbd> <kbd>i</kbd> | Select all, none or invert | <kbd>d</kbd> | Details |
| <kbd>A</kbd> | Select safe items only | <kbd>o</kbd> | Reveal in the file manager |
| <kbd>x</kbd> | Always exclude | <kbd>r</kbd> | Rescan |
| <kbd>Enter</kbd> | Review and clean | <kbd>?</kbd> | Help |

At the confirmation step, each item gets its own prompt: <kbd>y</kbd> remove · <kbd>n</kbd> skip · <kbd>a</kbd> yes to all remaining · <kbd>q</kbd> stop. Items rated *caution* are always confirmed one at a time and need three checks in a row:

```mermaid
sequenceDiagram
    actor You
    participant ST as SmartTrash
    participant OS as Operating system
    You->>ST: Remove a caution item
    ST->>You: 1. Account password
    You->>ST: password
    ST->>OS: Verify it (never stored or logged)
    OS-->>ST: Correct
    ST->>You: 2. Type the item's exact name
    You->>ST: build
    ST->>You: 3. Solve 7 × 8 + 13
    You->>ST: 69
    ST->>ST: Revalidate the path, then move it to the Trash
```

Three wrong attempts at any step skip the item, and a wrong math answer gets a new question. On a system where SmartTrash cannot verify passwords, the terminal UI asks only for the name and the math check.

### Web UI

```sh
smarttrash web                         # serves on 127.0.0.1 and opens the browser
smarttrash web --port 8080 --no-open
smarttrash web --no-login              # skip the sign-in (single-user machines)
```

**Sign-in.** Before the page shows anything, it asks for the password of the account that started `smarttrash web`. The operating system checks it, and SmartTrash never stores or logs it:

| OS | How the password is checked |
|---|---|
| macOS | Directory Services: `dscl /Search -authonly` |
| Linux | The PAM helper `unix_chkpwd`, the same one screen lockers use |
| Windows | The Windows logon API (`LogonUser`). With a Microsoft account, use its password, not the PIN. |

If SmartTrash cannot verify passwords on your system, `smarttrash web` refuses to start and says why. Use the terminal UI or `--no-login` instead. `smarttrash doctor` shows whether the check is available.

The web UI offers the same workflow with more room to explore:

- a sidebar layout with a command palette (<kbd>⌘</kbd> <kbd>K</kbd> / <kbd>Ctrl</kbd> <kbd>K</kbd>), keyboard shortcuts (<kbd>?</kbd>) and a light, dark or system theme
- an overview of free space per drive, the last scan and the space reclaimed over time
- a live scan view with elapsed time, throughput and space found per ecosystem
- a zoomable squarified treemap, and breakdowns by ecosystem, activity age and risk
- a sortable, filterable, grouped result list with keyboard control, quick selections and a details drawer
- CSV and JSON export of the results shown (CSV cells are escaped against formula injection)
- the per-item confirmation flow, with the three checks for high-risk items
- history with totals, a chart, undo and purge
- the full settings editor, appearance settings and an About panel

It uses the same configuration, rules, safety guard and journal as the terminal UI.

<details>
<summary><b>How the local server stays safe on a shared machine</b></summary>

| Control | Detail |
|---|---|
| Loopback only | Binds to `127.0.0.1` and never to other interfaces. |
| Link token | 256-bit random token per run, delivered in the URL fragment (which browsers do not send to the server), required as a header on every API call, and compared in constant time. |
| Sign-in | The account password, verified by the OS. Sessions are random IDs kept only as hashes; they end after 30 minutes idle, 12 hours in total, on sign-out, or when the server stops. |
| Lockout | After 5 wrong passwords, sign-in pauses for 30 seconds, doubling with each further failure up to 15 minutes. The high-risk checks share the counter. |
| High-risk items | The server removes a caution item only with a single-use challenge (5 minutes, issued after the password is checked again) plus the typed name and the right answer. A request without them is refused, even from outside the page. |
| DNS rebinding | Requests whose `Host` is not `127.0.0.1:<port>` or `localhost:<port>` are rejected. |
| CSRF | State-changing requests require a same-origin `Origin` and `Content-Type: application/json`. Bodies are capped at 1 MB. |
| Content Security Policy | `default-src 'none'`, scripts and styles from self only, no inline code, `frame-ancestors 'none'`. |
| Rendering | All file names are rendered as text nodes, never as HTML. |
| Assets | Embedded in the binary with `go:embed`. No CDN or external requests. |

Typed confirmations are enforced by the server, not only by the page:

- deep-scan consent requires `scan system`
- permanent deletion requires `delete`
- purge requires `purge`
- caution items require the password, the typed name and the math answer, even with `--no-login`

</details>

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
| `smarttrash web [--port N] [--no-open] [--no-login]` | Local web UI, behind the account-password sign-in |
| `smarttrash setup [--defaults]` | Re-run the setup wizard |
| `smarttrash scan [PATH] [--scope project\|roots\|home\|system] [--deep] [--json]` | Scan and report; never deletes |
| `smarttrash clean [PATH] [--dry-run]` | Interactive clean with per-item confirmation |
| `smarttrash history` | List past sessions |
| `smarttrash undo [SESSION]` | Restore a session from the Trash (macOS, Linux) |
| `smarttrash purge [--older-than 720h]` | Permanently delete only items SmartTrash moved to the Trash (macOS, Linux) |
| `smarttrash rules list` / `rules test PATH` | Inspect the rule catalog, or test which rule matches a path |
| `smarttrash protect list\|check\|add\|remove` | Inspect or extend the protected paths |
| `smarttrash doctor` | Environment, permission and configuration checks |
| `smarttrash config path\|show` | Locate or print the configuration |
| `smarttrash version` | Version, rule catalog version and credits |

Global flags: `--no-color`, `--no-anim`, `--allow-elevated`. SmartTrash refuses to run as root or Administrator unless you pass `--allow-elevated`, and it never needs elevation.

<div align="right"><a href="#readme-top">Back to top</a></div>

## Detection

| Group | Examples | Action |
|---|---|---|
| Project artifacts | `node_modules`, `.next`, `dist` (git-ignored), `.venv`, `__pycache__`, `target/`, `build/`, `obj/`, `.gradle`, `Pods`, `.dart_tool`, `zig-cache`, `.terraform`, Unity `Library/`: about 45 rules across 20+ ecosystems | Removable after confirmation |
| Developer caches | npm, yarn, pnpm, bun, pip, uv, Poetry, conda, Cargo, Go build and module cache, Gradle, Maven, NuGet, Composer, CocoaPods, Homebrew, Xcode DerivedData and DeviceSupport, Playwright, Hugging Face | Removable after confirmation |
| System and app caches (deep scan) | `~/Library/Caches/*`, `~/.cache/*`, `%TEMP%` entries older than 7 days, browser caches, crash reports, logs | Removable after confirmation |
| Clutter | `.DS_Store`, `Thumbs.db`, `npm-debug.log`, old installers in Downloads (caution) | Removable after confirmation |
| High-storage (deep scan) | Folders of 500 MB or more, files of 1 GB or more, simulators, iOS backups, Docker data, large app data | View only, with advice |

Rules are evidence-based. `target/` requires `Cargo.toml` or `pom.xml`, and a virtualenv must contain `pyvenv.cfg`. Generic names such as `build/` and `dist/` must be git-ignored or untracked, or they are raised to *caution*. Each item carries a risk level:

| Risk | Meaning | Preselected |
|---|---|---|
| ![safe](https://img.shields.io/badge/safe-7fdcb9?style=flat-square) | Regenerated automatically | Yes |
| ![moderate](https://img.shields.io/badge/moderate-f1cf7a?style=flat-square) | Needs a reinstall or rebuild | Not in projects active within `stale_days` |
| ![caution](https://img.shields.io/badge/caution-f39aae?style=flat-square) | Expensive or impossible to regenerate | Never; always confirmed on its own |

## Safety model

An item must pass every layer of protection, both when it is discovered and again immediately before it is removed.

1. **Platform identification.** SmartTrash detects the OS, version, architecture, volumes and mount points first. If it cannot verify the system, it runs read-only: scanning works and removal is disabled.
2. **Compiled-in protected paths**, in three tiers:
   - *Forbidden*: never read or deleted, for example `/`, `/System`, `/usr`, `C:\Windows`, `Program Files`, `~/.ssh` and cloud-synced folders.
   - *Restricted*: only exact allowlisted caches inside may be removed, for example `~/Library`, `AppData` and `/tmp`.
   - *Anchors*: never deleted themselves, for example home, Desktop and Documents.

   Your configuration can add protected paths but cannot remove built-in ones (`smarttrash protect list`).
3. **Structural rules.**
   - Mount points, drive roots, hidden folders directly under home, and anything fewer than three levels deep are never deletable.
   - Version-control directories (`.git`, `.hg`, `.svn`, …) are protected everywhere.
   - A candidate that contains a repository is never offered, and the permanent remover refuses to delete one.
4. **Evidence and git state.** A rule matches only if its marker files exist. Generic candidates are checked with `git ls-files`, so tracked files are never offered.
5. **Per-folder opt-out.** A `.smarttrashkeep` file excludes its folder and everything inside it.
6. **Consent.** Whole-system scanning requires typing `scan system` once. The same applies to choosing `/`, a drive root, a mount point or a parent of the home folder as a "project" or workspace folder. Every removal is confirmed. Batch mode asks once per batch, and requires typing `delete` for permanent mode or for selections of 10 GB or more. Items rated caution are always confirmed one at a time, with the account password, the typed name and a math check.
7. **Revalidation before removal.** The guard runs again immediately before each item is removed. The path must not have become a symlink, it must be the same filesystem object (inode or file ID), and its markers and rule must still hold. Anything that changed is skipped and reported.
8. **Reversible removal and journal.** Items are moved to the native Trash:
   - macOS: `~/.Trash` or the per-volume `.Trashes`, by rename
   - Linux: the FreeDesktop.org trash specification
   - Windows: the Recycle Bin, via the shell

   An append-only JSONL journal is written before and after each operation, so `undo` and `purge` stay accurate even after a crash. The permanent remover never follows symlinks or crosses filesystems.

> [!CAUTION]
> Permanent mode (`general.delete_mode = "permanent"`) skips the Trash. SmartTrash asks you to type `delete` before it uses it, and it cannot undo those removals.

## Architecture

```mermaid
flowchart TB
    cmd["cmd/smarttrash"] --> cli["internal/cli<br/>Cobra commands, exit codes"]
    cli --> tui["internal/tui<br/>Bubble Tea terminal UI"]
    cli --> web["internal/web<br/>net/http + embedded UI"]
    tui --> app["internal/app<br/>Env: config, platform, guard, rules"]
    web --> app
    app --> platform --> safety --> rules --> scanner --> cleaner --> history
```

<details>
<summary><b>Package responsibilities</b></summary>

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

</details>

The web UI uses the same core packages as the terminal UI. Scan results are streamed incrementally (`GET /api/scan?since=N`), and cleanups run one item per request (`POST /api/clean/item`), so each confirmation maps to exactly one server-side removal.

## Configuration

The configuration file is TOML:

| OS | Configuration file | History and state |
|---|---|---|
| macOS | `~/Library/Application Support/smarttrash/config.toml` | `~/Library/Application Support/smarttrash/state/` |
| Linux | `$XDG_CONFIG_HOME/smarttrash/config.toml` (default `~/.config/smarttrash/`) | `$XDG_STATE_HOME/smarttrash/` (default `~/.local/state/smarttrash/`) |
| Windows | `%APPDATA%\smarttrash\config.toml` | `%LOCALAPPDATA%\smarttrash\` |

`smarttrash config path` prints the resolved path. Two environment variables override the locations: `SMARTTRASH_CONFIG` for the config file and `SMARTTRASH_STATE` for the history and state directory. They are useful for tests and for isolated profiles.

<details>
<summary><b>All settings and custom rules</b></summary>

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

</details>

## Development

```sh
go build ./...
go test ./...                                          # unit and integration tests
go test -race ./internal/scanner/ ./internal/cleaner/ ./internal/web/
go test -run='^$' -fuzz=FuzzCheckDeletable ./internal/safety/
GOOS=windows go vet ./... && GOOS=linux go vet ./...   # cross-platform checks
gofmt -l .
```

### Releasing

Releases are built by [GoReleaser](https://goreleaser.com) from `.goreleaser.yaml`. CI tests every push to `main` on macOS, Linux and Windows, so tag a commit whose CI run is green. Pushing a version tag runs `.github/workflows/release.yml`: the tests run once more on Linux, then six static binaries (darwin, linux and windows on amd64 and arm64) are archived, checksummed and published as a GitHub release with notes grouped from the commit messages.

```sh
git tag -a v1.0.1 -m "SmartTrash v1.0.1"
git push origin v1.0.1                     # a suffix such as v1.1.0-rc.1 publishes a pre-release

goreleaser release --snapshot --clean      # dry run into dist/, publishes nothing
```

The tag sets the version string through `-X github.com/avik-root/SmartTrash/internal/app.Version`. A plain `go build` reports `1.0.0-dev`. The binary does not update itself, so download the new release or rebuild after pulling changes.

<details>
<summary><b>Conventions</b></summary>

- **Fixtures.** Tests create fixtures under the package directory (`testtmp-*`, git-ignored) via `internal/testutil`, not in the system temp folder. On macOS, the system temp folder is under `/private`, which the guard deliberately refuses to touch. Tests that need configuration set `SMARTTRASH_CONFIG` and `SMARTTRASH_STATE` to temporary paths and must never use the developer's real profile.
- **Adding a rule.** Add an entry to `internal/rules/catalog.go` with marker files, a risk level and a `regenerate` hint. `internal/rules/rules_test.go` checks that the catalog is well-formed and that directory rules require evidence.
- **Changing the guard.** Extend the OS tables in `internal/safety/tables.go` and add cases to `guard_test.go`. Any change that could widen what is deletable needs a test showing that it does not.
- **Web assets.** These are plain files in `internal/web/static`, embedded at build time. Do not add inline scripts or styles, which the CSP blocks, and never build DOM from data with `innerHTML`.
- **Browser testing.** `SMARTTRASH_UI_HARNESS=1 go test -v -run TestUIHarness -timeout 0 ./internal/web` serves the web UI over a fixture workspace with a fake password check (`correct horse battery staple`) and prints the link. Add `SMARTTRASH_UI_NOLOGIN=1` to start it as with `--no-login`.
- **No emoji in UI text.** Use text labels and the existing line icons.
- **Brand files.** The logo is a bin of three layers with the middle one pulled out. `website/public/favicon.svg` (transparent; its colors follow the light or dark theme), `internal/web/static/favicon.svg` and the README art in `.github/assets/` share one geometry.

</details>

The product requirements and design rationale are in [PRD.md](PRD.md).

## Troubleshooting

<details>
<summary><b>Common problems and how to fix them</b></summary>

| Symptom | Resolution |
|---|---|
| `go.mod requires go >= 1.27.4` | Your Go is older than the project needs. Update Go as shown in your platform guide, or build with `GOTOOLCHAIN=auto` (PowerShell: `$env:GOTOOLCHAIN = "auto"`). |
| `command not found: smarttrash` (macOS, Linux) | `~/.local/bin` is not on `PATH`. Follow the `PATH` step in the [macOS](#2-build-and-install-smarttrash-on-macos) or [Linux](#2-build-and-install-smarttrash-on-linux) guide, then open a new terminal. Check with `which smarttrash`. |
| `'smarttrash' is not recognized` (Windows) | The install folder is not on `PATH`, or the terminal was opened before `PATH` changed. Follow the [Windows](#2-build-and-install-smarttrash-on-windows) `PATH` step, reopen the terminal, and check with `Get-Command smarttrash`. |
| `refusing to run as root/Administrator` | Run SmartTrash as your normal user: no `sudo`, and not from an elevated terminal. |
| Blank screen at startup | SmartTrash queries the terminal background color with a 600 ms limit. If the screen stays blank, run with `--no-anim` and report your terminal and `$TERM`. |
| "Please enlarge the terminal" | The terminal UI needs at least 60×18 cells. |
| Browser does not open for `smarttrash web` | There is no desktop browser handler (on Linux, `xdg-open` from `xdg-utils`). Use `--no-open` and open the printed link yourself. |
| Web UI shows "Connect this tab to SmartTrash" | The page needs the tokenized link printed by `smarttrash web`. Each run issues a new link. |
| `smarttrash web` says it cannot verify passwords | On Linux, install the PAM helper `unix_chkpwd` (package `libpam-runtime` on Debian and Ubuntu, `pam` elsewhere). Otherwise use the terminal UI, or `smarttrash web --no-login`. |
| Web sign-in rejects a correct password (Windows) | With a Microsoft account, enter the account password, not the Windows Hello PIN. |
| "Too many wrong passwords" | Sign-in pauses for 30 seconds after 5 failures, doubling up to 15 minutes. Wait, or restart `smarttrash web`. |
| `no trash available for this location` (Linux, macOS) | The drive has no usable trash folder, for example because it is read-only or a trash folder cannot be created on it. Skip the item, or choose permanent mode for that cleanup. |
| Deep scan finds little on macOS | Grant Full Disk Access to your terminal (System Settings › Privacy & Security). `smarttrash doctor` reports the current state. |

</details>

## Website

`website/` holds the product site and documentation. It is a React app built with Vite and animated with Motion, and every page is prerendered to static HTML, so it loads fast, can be indexed and stays readable without JavaScript. Its design system follows [UI UX Pro Max](https://github.com/nextlevelbuilder/ui-ux-pro-max-skill) (developer-tool and open-source landing styles), finished in a liquid glass style with a restrained palette. It needs Node.js 20.19 or later.

- **Light and dark themes.** The site follows the visitor's system setting. The toggle in the header switches between light and dark, and the footer offers System, Light and Dark. The choice is remembered. Terminals and code blocks stay dark in both themes.
- **Shows the visitor's OS.** A tiny script (`public/boot.js`) runs before the first paint. It applies the theme and detects macOS, Linux or Windows, so the first frame already has the right colours and the install commands, keyboard hints and wording for the visitor's system. A choice made with the OS switcher is remembered.
- **SEO.** Each page has its own title, description, canonical URL, Open Graph and Twitter tags and JSON-LD (`SoftwareApplication`, `TechArticle`, `BreadcrumbList`). The build also writes `sitemap.xml` and `robots.txt`, and preloads the fonts.
- **Legal pages.** The Privacy Policy and the Terms and Conditions are at `/privacy` and `/terms`. Their text lives in `website/src/legal.tsx`.

```sh
cd website
npm ci             # install dependencies
npm run dev        # dev server with hot reload, http://127.0.0.1:5173
npm run build      # client and server builds, then prerender every page into dist/
npm run serve      # preview dist/ with the production headers, http://127.0.0.1:4173
```

Documentation pages are HTML files in `website/content/docs`, listed in `DOCS_NAV` in `website/build/docs-plugin.ts`.

To host it on Vercel, import the repository and set **Root Directory** to `website`. `vercel.json` already sets the install and build commands, the output folder, clean URLs and security headers. Set `SITE_URL` (for example `https://smarttrash.example`) to get canonical URLs, Open Graph images and a sitemap; on Vercel, the production domain is used automatically.

## Contributing

Issues and pull requests are welcome. Before you open a pull request, run the checks under [Development](#development). If a change could widen what SmartTrash may delete, include a test that shows it does not. Please report bugs with your OS, terminal and the output of `smarttrash doctor`, and leave out private file paths.

## Author

<a href="https://itsavik.com"><img src="internal/web/static/itsavik.svg" width="44" height="44" alt="itsavik logo" align="left"></a>

SmartTrash is designed and developed by **itsavik** ([itsavik.com](https://itsavik.com)).<br>
Source: [github.com/avik-root/SmartTrash](https://github.com/avik-root/SmartTrash)

## License

MIT. See [LICENSE](LICENSE).

<div align="center">
  <br>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/assets/logo-dark.svg">
    <img src=".github/assets/logo-light.svg" width="40" height="40" alt="SmartTrash logo">
  </picture>
  <br>
  <sub>Built by <a href="https://itsavik.com">itsavik</a> · <a href="#readme-top">Back to top</a></sub>
</div>
