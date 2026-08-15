---
Description: AI Agent Guidance for Go File Splitter & Joiner
---

# AGENTS.md — AI Agent Guidance for Go File Splitter & Joiner

This document provides system guidelines, design patterns, architecture rules, and operational requirements for AI coding agents (e.g., Codex, Claude, ChatGPT, GitHub Copilot) working on this repository.

---

## 1. Project Overview & Scope

- **Project Name:** Go Cross-Platform Binary File Splitter & Joiner
- **Language:** Go (Golang 1.20+)
- **GUI Framework:** Fyne (`fyne.io/fyne/v2`)
- **Primary Objective:** Deliver a lightweight, portable, single-binary cross-platform desktop application for splitting and merging large files purely on raw binary streams, featuring real-time SHA-256 checksum generation and verification.
- **Target Platforms:** Windows (x86_64), Linux (Debian, Ubuntu, Linux Mint, Fedora - x86_64 & ARM64).

---

## 2. Core Architectural Principles

When extending or modifying this project, AI agents MUST adhere to these architectural rules:

### A. Pure Binary Operation (Zero Compression)
- **Do NOT** introduce compression algorithms (ZIP, GZIP, LZ4, 7z) into the core split/merge logic.
- All file operations must work strictly via byte streams (`io.Reader`, `io.Writer`, `io.MultiWriter`, `io.CopyBuffer`).
- Buffer sizes for file I/O must remain configurable, defaulting to **1MB - 4MB** to maximize SSD/HDD disk throughput without triggering high RAM consumption.

### B. Standard Format Compatibility
- **Split Naming Scheme:** Target file path + `.ksplit_001`, `.ksplit_002`, `.ksplit_003`, ..., `.ksplit_NNN` (3-digit zero-padded extension).
- **Checksum Storage:** Companion metadata file alongside each chunk, named `<filename>.ksplit_<part_num>_sha` containing the plain hexadecimal SHA-256 digest string.
- The merger module MUST be capable of identifying and assembling files matching the `.ksplit_001` entry point sequentially until no further parts are found.

### C. Concurrent Hardware Optimization & Responsiveness
- **Non-blocking UI:** ALL heavy file I/O, hash calculation, and chunk processing MUST run inside dedicated Goroutines (`go func()`).
- **UI Thread Safety:** Never manipulate Fyne GUI elements directly from a background Goroutine unless routed appropriately or using thread-safe channels/bindings.
- **Atomic Operations:** Use `io.MultiWriter` to compute checksums *concurrently* during byte streaming, ensuring single-pass processing over disk files rather than reading files twice.

---

## 3. Key Modules & Technical Requirements

```
.
├── main.go               # Application entry point, GUI layout & event handlers
├── pkg/
│   ├── splitter/         # Binary file chunking & SHA-256 generation
│   ├── merger/           # Sequential byte joining & checksum verification
│   └── checksum/         # Standalone hash verification utilities
├── go.mod
├── go.sum
└── AGENTS.md             # AI Agent instructions (this file)
```

### Module Responsibilities:

1. **`splitter` Package:**
   - Input: Source file path, chunk size in bytes, progress callback `func(float64)`.
   - Output: Sequential `.NNN` binary chunks and `.sha256` metadata files.
   - Requirement: Handle edge cases (e.g., file sizes smaller than chunk size, disk space exhaustion, read-only target directories).

2. **`merger` Package:**
   - Input: Path to `.001` initial chunk, progress callback `func(float64)`.
   - Verification Step: Read `<chunk>.sha256`, compute actual chunk SHA-256 hash. If mismatch occurs, **abort immediately** with a clear error specifying the corrupted chunk index.
   - Output: Restored original file (without the `.001` suffix).

3. **`checksum` Package:**
   - Utility functions for streaming SHA-256 hash calculation using `crypto/sha256`.

---

## 4. Coding Standards & Conventions

1. **Error Handling:**
   - Never suppress or ignore errors (`_ = err` is strictly prohibited in file I/O logic).
   - Wrap errors with actionable context using `fmt.Errorf("splitter: failed to open source file: %w", err)`.

2. **Cross-Platform Path Hygiene:**
   - Always use `path/filepath` for filesystem paths, never hardcode forward (`/`) or backslashes (`\`).
   - Ensure permissions for created files use cross-platform safe modes (e.g., `0644` for data files, `0755` for executables).

3. **Performance & Memory Management:**
   - Reuse byte slices via a buffer pool (`sync.Pool`) or fixed allocations when handling high-frequency byte copying.
   - Ensure all `os.File` handles are explicitly closed via `defer file.Close()` immediately after successful error checking.

---

## 5. Build, Packaging & Cross-Compilation Rules

Agents generating build scripts, CI/CD pipelines (GitHub Actions), or local build instructions must enforce these flags:

### A. Windows Native GUI Build (Hides Console Window)
```bash
GOOS=windows GOARCH=amd64 go build -ldflags="-H windowsgui -s -w" -o dist/FileSplitter.exe main.go
```

### B. Linux Portable Binary
```bash
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o dist/FileSplitter-linux-amd64 main.go
```

### C. Flags Explanation:
- `-H windowsgui`: Prevents the `cmd.exe` terminal window from launching on Windows.
- `-s -w`: Strips debugging symbols and DWARF symbol tables to minimize binary footprint (typically reducing binary size by ~30%).

---

## 6. Testing & Quality Assurance Requirements

When modifying code in this project, AI agents should provide or update unit tests:

- **Unit Tests (`*_test.go`):**
  - Test binary roundtrip integrity: Generate dummy random binary data (e.g., 50MB) -> Split into 5MB chunks -> Verify SHA-256 hashes -> Merge chunks -> Assert `SHA256(Original) == SHA256(Merged)`.
  - Test corruption detection: Artificially alter 1 byte in a `.002` chunk -> Attempt merge -> Verify that `merger` returns checksum error and halts.
  - Test non-existent file handling, invalid split sizes (0 or negative MB), and missing intermediate chunks.

---

## 7. Instructions for AI Agents Working on Issues

When tasked with a feature request or bug fix:
1. **Understand Constraints:** Check if the requested change violates "Pure Binary Operation" or "Zero External Runtime Dependencies".
2. **GUI/Core Separation:** Maintain a clear boundary between UI code (`fyne`) and core engine logic (`splitter`, `merger`). Engine code must have zero dependencies on Fyne packages so it can be tested in pure CLI unit tests.
3. **Verify Cross-Platform Readiness:** Double-check that new OS calls or file handling logic work identically on Linux and Windows.
