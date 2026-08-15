# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/).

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
- Prebuilt binaries for Linux (`bin/ksplit-linux-amd64-v1.0.0`) and Windows (`bin/ksplit-windows-amd64-v1.0.0.exe`).
- MIT license (`LICENSE`).
