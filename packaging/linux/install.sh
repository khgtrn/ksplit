#!/usr/bin/env bash
# Installs KSplit for the current user: copies the binary to ~/.local/bin,
# the icon into the hicolor icon theme, and registers a .desktop entry so
# desktop environments (GNOME Shell's dash, taskbars, app grids...) show the
# real KSplit icon instead of falling back to a generic one. Running the
# downloaded binary directly (without this step) still works, but most
# docks only pick up the correct icon for windows that match an installed
# .desktop entry's StartupWMClass.
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "$script_dir/../.." && pwd)"

binary="$(ls "$repo_root"/bin/ksplit-v*-linux-amd64 2>/dev/null | sort -V | tail -n1 || true)"
if [ -z "$binary" ]; then
    echo "error: no bin/ksplit-v*-linux-amd64 binary found; build it first (make build-linux)" >&2
    exit 1
fi

bin_dir="$HOME/.local/bin"
icon_dir="$HOME/.local/share/icons/hicolor/256x256/apps"
desktop_dir="$HOME/.local/share/applications"

mkdir -p "$bin_dir" "$icon_dir" "$desktop_dir"

install -m 0755 "$binary" "$bin_dir/ksplit"
install -m 0644 "$repo_root/img/ksplit.png" "$icon_dir/ksplit.png"
install -m 0644 "$script_dir/ksplit.desktop" "$desktop_dir/ksplit.desktop"

if command -v update-desktop-database >/dev/null 2>&1; then
    update-desktop-database "$desktop_dir" >/dev/null 2>&1 || true
fi
if command -v gtk-update-icon-cache >/dev/null 2>&1; then
    gtk-update-icon-cache -f "$HOME/.local/share/icons/hicolor" >/dev/null 2>&1 || true
fi

echo "Installed:"
echo "  $bin_dir/ksplit"
echo "  $icon_dir/ksplit.png"
echo "  $desktop_dir/ksplit.desktop"
echo
if [[ ":$PATH:" != *":$bin_dir:"* ]]; then
    echo "Note: $bin_dir is not on your PATH. Add it (e.g. in ~/.bashrc) so 'ksplit' can be launched from a terminal;"
    echo "it will still appear in your application menu/dock either way."
fi
