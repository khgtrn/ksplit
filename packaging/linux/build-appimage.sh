#!/usr/bin/env bash
# Packages the already-built Linux binary (bin/ksplit-v$VERSION-linux-amd64)
# into a single self-contained bin/ksplit-v$VERSION-x86_64.AppImage. Unlike
# running the raw binary, an AppImage carries its own .desktop entry and
# icon, so desktop environments that support AppImage integration (e.g. via
# AppImageLauncher) register the real KSplit icon automatically on first
# run — no separate install step needed on those systems. On a system with
# no AppImage integration it still just runs like the plain binary.
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "$script_dir/../.." && pwd)"
version="${VERSION:?VERSION must be set, e.g. VERSION=1.0.0 packaging/linux/build-appimage.sh}"

binary="$repo_root/bin/ksplit-v$version-linux-amd64"
if [ ! -x "$binary" ]; then
    echo "error: $binary not found; run 'make build-linux' first" >&2
    exit 1
fi

work_dir="$(mktemp -d)"
trap 'rm -rf "$work_dir"' EXIT

appdir="$work_dir/KSplit.AppDir"
mkdir -p "$appdir/usr/bin" "$appdir/usr/share/icons/hicolor/256x256/apps" "$appdir/usr/share/applications"

install -m 0755 "$binary" "$appdir/usr/bin/ksplit"
install -m 0644 "$repo_root/img/ksplit.png" "$appdir/usr/share/icons/hicolor/256x256/apps/ksplit.png"
install -m 0644 "$repo_root/img/ksplit.png" "$appdir/ksplit.png"
install -m 0644 "$script_dir/ksplit.desktop" "$appdir/usr/share/applications/ksplit.desktop"
install -m 0644 "$script_dir/ksplit.desktop" "$appdir/ksplit.desktop"
install -m 0755 "$script_dir/AppRun" "$appdir/AppRun"

cache_dir="$script_dir/.cache"
appimagetool="$cache_dir/appimagetool-x86_64.AppImage"
if [ ! -x "$appimagetool" ]; then
    echo "Downloading appimagetool..."
    mkdir -p "$cache_dir"
    curl -fsSL -o "$appimagetool" \
        https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-x86_64.AppImage
    chmod +x "$appimagetool"
fi

output="$repo_root/bin/ksplit-v$version-x86_64.AppImage"
ARCH=x86_64 "$appimagetool" --appimage-extract-and-run "$appdir" "$output"

echo "Built: bin/ksplit-v$version-x86_64.AppImage"
