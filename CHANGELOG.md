# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/).

## [1.0.1] - 2026-08-27

### Added

- Application icon (`img/ksplit.png`), embedded into the binary and set via `application.SetIcon`; shown in the titlebar, alt-tab, and Linux dock/taskbar.
- `packaging/linux/ksplit.desktop` and `packaging/linux/install.sh`: registers KSplit for the current user (`~/.local/bin`, `~/.local/share/applications`, hicolor icon theme, no root needed) so docks that key off an installed `.desktop` entry show the real icon instead of falling back to a generic one.
- `make build-appimage` and `packaging/linux/build-appimage.sh`: packages the Linux binary into a self-contained `bin/ksplit-v<VERSION>-x86_64.AppImage` with its own bundled `.desktop` entry and icon.
- [README.vi.md](README.vi.md): full Vietnamese translation of the README, cross-linked with the English version.
- README guidance for the Windows SmartScreen "Windows protected your PC" warning on the unsigned `.exe` (click **More info** → **Run anyway**) and for the required `chmod +x` on the Linux binary.

### Changed

- The app now starts with the **Light** theme by default instead of following the OS light/dark preference, with a Light/Dark toggle button to switch manually.
- Renamed the release binaries for consistency: `ksplit-linux-amd64-v<VERSION>` → `ksplit-v<VERSION>-linux-amd64`, `ksplit-windows-amd64-v<VERSION>.exe` → `ksplit-v<VERSION>-windows-amd64.exe`.

### Fixed

- On X11 (Linux), the window title shown by some docks/taskbars was mangled for non-ASCII text (Vietnamese diacritics, "—") because the process locale was left at `"C"`; the app now forces a UTF-8 locale (falling back to `C.UTF-8` when the environment doesn't provide one) so `WM_NAME`/`_NET_WM_NAME` are always correct.
- `WM_CLASS` — a separate X11 property some docks use to label a running app, and which is always plain Latin-1 with no UTF-8 support — was previously set to the full localized window title and displayed as mojibake; it's now fixed to the ASCII string `"KSplit"`, independent of the (still fully localized) window title.

## [1.0.0] - 2026-08-15

### Added

- Cross-platform desktop GUI (Fyne) for splitting and joining binary files, with **Split** and **Merge** tabs.
- `pkg/splitter`: splits a source file into `.ksplit_001`, `.ksplit_002`, ... parts at a configurable size (MB/GB), computing SHA-256 in the same pass as the disk write via `io.MultiWriter`, and generating a companion `.ksplit_NNN_sha` checksum file for each part.
- `pkg/merger`: automatically discovers parts starting from `.ksplit_001`, verifies every checksum before joining, and stops immediately with a clear error if data corruption or a missing intermediate part is detected.
- `pkg/checksum`: utilities for computing and reading/validating SHA-256 digests.
- `pkg/preflight`: pre-run checks for splitting/merging — valid paths, filenames valid across Windows/Linux, destination directory write permission, sufficient free disk space (including a safety margin), and avoiding conflicts with a previous split's output; errors are returned as structured error codes (`preflight.Error`) so the UI layer can localize them per language.
- `pkg/i18n`: multi-language support for Vietnamese / English, switchable at runtime.
- Drag & drop support for the app window, automatically detecting `.ksplit_001` files to switch to the Merge tab.
- All I/O and hashing run in the background (goroutines), keeping the UI responsive.
- Docker-based dev environment (`Dockerfile`, `docker-compose.yaml`) and a `Makefile` with `run`, `test`, `build`, `build-linux`, `build-windows` targets.
- `AGENTS.md` (architectural guidance for AI coding agents) and `WorkflowAndBuild.md` (split/merge workflow & build instructions) documentation.
- `DEVELOPMENT.md` documenting the project layout, Docker-based dev environment, manual build steps, and test suite, keeping `README.md` focused on downloading and using prebuilt binaries.
- Test suite for `splitter`, `merger`, `preflight`, and `i18n`, including a full data round-trip integrity test and checksum corruption detection.
- Prebuilt binaries for Linux (`bin/ksplit-v1.0.0-linux-amd64`) and Windows (`bin/ksplit-v1.0.0-windows-amd64.exe`).
- MIT license (`LICENSE`).
