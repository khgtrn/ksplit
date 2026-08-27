# Development

This document covers building KSplit from source, the Docker-based dev environment, and running the test suite. For usage instructions and prebuilt binaries, see [README.md](README.md).

## Project layout

```
.
├── main.go               # Entry point, Fyne UI layout & event handlers
├── pkg/
│   ├── splitter/         # Binary file chunking & SHA-256 generation
│   ├── merger/           # Sequential part discovery, verification & joining
│   ├── checksum/         # SHA-256 compute/read utilities
│   ├── preflight/         # Pre-run checks (paths, permissions, free space, ...)
│   └── i18n/             # Vietnamese / English translations
├── Dockerfile, docker-compose.yaml, Makefile  # Build/dev environment
├── AGENTS.md             # Architectural guidance for AI coding agents
└── WorkflowAndBuild.md   # Split/merge workflow & manual build instructions
```

## Requirements

- [Go](https://go.dev) 1.26+ (see `go.mod`).
- [Docker](https://www.docker.com) & Docker Compose (recommended, so Fyne's native dependencies don't need to be installed directly on the host).
- When cross-compiling for Windows from Linux: `mingw-w64` (already included in the project's Docker image).

## Running with Docker (recommended)

The project ships with a `Dockerfile`, `docker-compose.yaml`, and `Makefile` so Fyne's native dependencies never need to be installed on the host.

```bash
cp .env.example .env        # adjust APP_NAME/VERSION/GO_VERSION if needed
docker compose up -d --build
```

Then use the Make targets (each runs `go mod tidy` first):

```bash
make run             # go run . inside the container (forward DISPLAY to show the GUI)
make test            # go test ./...
make build            # build both Linux & Windows binaries into bin/
make build-linux      # build the Linux binary only
make build-windows    # build the Windows binary (.exe) only
make build-appimage   # package the Linux binary as a self-contained AppImage
make bash             # open a shell inside the container for manual steps
```

Built binaries are placed at `bin/ksplit-v<VERSION>-linux-amd64`, `bin/ksplit-v<VERSION>-windows-amd64.exe`, and `bin/ksplit-v<VERSION>-x86_64.AppImage`.

`make build-appimage` depends on `build-linux` and runs [packaging/linux/build-appimage.sh](packaging/linux/build-appimage.sh) inside the container, which assembles an AppDir from the built binary, `img/ksplit.png`, and [packaging/linux/ksplit.desktop](packaging/linux/ksplit.desktop), then packages it with `appimagetool`. `appimagetool` is downloaded once into `packaging/linux/.cache/` (gitignored) and reused on later builds. It runs with `--appimage-extract-and-run` so it works without FUSE inside the container.

`make build-windows` cross-compiles the OpenGL/GLFW cgo bindings through `mingw-w64` and can take several minutes on a clean cache — it is not stuck. Let it finish once; the `go-build-cache` Docker volume then makes later builds much faster. If you cancel it (Ctrl-C, closing the terminal), only the local `docker compose exec` client is killed — the `go build`/`gcc` processes keep running inside the long-lived dev container and will slow down every subsequent attempt. If a build ever seems to be taking far longer than before, run `docker compose restart ksplit` to clear any such leftover processes before retrying.

## Building manually (without Docker)

```bash
# Linux
go build -trimpath -ldflags="-s -w" -o ksplit .

# Windows (cross-compiled from Linux, requires mingw-w64)
CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc GOOS=windows GOARCH=amd64 \
  go build -trimpath -ldflags="-H windowsgui -s -w" -o ksplit.exe .
```

See [WorkflowAndBuild.md](WorkflowAndBuild.md) for more details.

## Testing

```bash
go test ./...
```

Main test groups:

- `splitter`: splits files and generates checksums correctly, rejects invalid input, and refuses to overwrite an existing split output.
- `merger`: verifies a correct round trip (SHA-256 of the original file matches the merged file), detects corrupted parts, and rejects merging when the wrong entry file is chosen or an intermediate part is missing.
- `preflight`: validates filenames across platforms, computes the free-space safety margin, and produces correctly localized error messages.
- `i18n`: every translation key exists in both languages, and language switching works correctly.
