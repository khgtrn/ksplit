# KSplit — Binary File Splitter & Joiner

KSplit is a cross-platform desktop application (Windows, Linux) written in Go + [Fyne](https://fyne.io) for **splitting** a large file into several smaller parts and **joining** them back into the original file. All operations work purely on raw binary byte streams (no compression), with SHA-256 verification for every part to guarantee data integrity.

## Features

- **Split:** divides a source file into sequential parts named `<filename>.ksplit_001`, `.ksplit_002`, ... at a size chosen by the user (MB/GB).
- **SHA-256 hashing in the same pass as disk writes:** each part is hashed while it is being written, so the file is never read twice just to compute a checksum. Every part gets a companion checksum file `<part>.ksplit_NNN_sha`.
- **Merge/Join:** select the `.ksplit_001` file and the app automatically discovers the subsequent parts in sequence, verifies every checksum first, and only joins them once everything matches 100%; if a part is corrupted, the process stops immediately and reports exactly which part failed.
- **Preflight checks:** validates paths, ensures filenames are valid across Windows/Linux, checks that the destination directory is writable, confirms there is enough free disk space (including a safety margin), and avoids overwriting or clashing with a previous split's output.
- **Non-blocking UI:** all file I/O and hashing run in the background, so the interface never freezes during large operations.
- **Drag & drop:** drop any file onto the window to auto-fill the Split or Merge tab (a `.ksplit_001` file is detected automatically).
- **Multi-language:** supports Vietnamese and English, switchable at runtime via the button in the top-right corner.

## Download & run

Prebuilt binaries are available in the [`bin/`](bin/) directory:

- Linux: `bin/ksplit-linux-amd64-v1.0.0`
- Windows: `bin/ksplit-windows-amd64-v1.0.0.exe`

**Linux**

```bash
chmod +x ksplit-linux-amd64-v1.0.0
./ksplit-linux-amd64-v1.0.0
```

**Windows**

Double-click `ksplit-windows-amd64-v1.0.0.exe` — no installation or extra dependencies required.

## File format

- Parts: `<original filename>.ksplit_001`, `.ksplit_002`, ... (3-digit zero-padded index).
- Companion checksum: `<part>.ksplit_NNN_sha` — contains the plain hexadecimal SHA-256 digest.
- Merging always starts from the `.ksplit_001` file and discovers subsequent parts in order, stopping when a part is missing or the last part is reached.

## Usage

1. Open the app and go to the **Split** tab: choose the source file, enter the size of each part (MB/GB), then click **Start splitting**.
2. Switch to the **Merge** tab: choose the `.ksplit_001` file (or drag & drop it) and click **Start joining** — the remaining parts and checksums are discovered and verified automatically before joining.
3. Toggle the UI language (VI/EN) using the button in the top-right corner of the window.

## Development

Building from source, the Docker-based dev environment, and running tests are covered in [DEVELOPMENT.md](DEVELOPMENT.md).

## License

Released under the [MIT License](LICENSE).
