#!/bin/sh
# Register this unpacked Client for the current user without editing shell files.
set -eu
dir=$(CDPATH= cd -P -- "$(dirname -- "$0")" && pwd)
target="$dir/lightstack"
test -x "$target" || { echo "Missing Client executable" >&2; exit 1; }
bin="${HOME:?}/.local/bin"
link="$bin/lightstack"
marker="$bin/.lightstack-cli-owner"
mode=${1:---path}
case "$mode" in
    --no-path|--remove|--path) ;;
    *) echo "Usage: sh cli-path.sh [--path|--no-path|--remove]" >&2; exit 2 ;;
esac
if [ -L "$marker" ]; then exit 1; fi
if [ -L "$link" ] && [ -f "$marker" ] && [ "$(readlink "$link")" = "$(cat "$marker")" ]; then
    previous=$(cat "$marker")
    if [ "$mode" != --path ] && [ "$previous" != "$target" ]; then exit 0; fi
    if [ "$mode" = --path ] && [ "$previous" = "$target" ]; then exit 0; fi
    if [ "$mode" = --path ]; then
        echo "Remove the previous link from its Client before switching." >&2
        exit 1
    fi
    unlink "$link"
    unlink "$marker"
    exit 0
fi
if [ "$mode" != --path ]; then exit 0; fi
if [ -L "$link" ] || [ -e "$link" ] || [ -e "$marker" ] || command -v lightstack >/dev/null 2>&1; then
    echo "Existing command or registration, leaving it intact." >&2
    exit 1
fi
mkdir -p "$bin"
(umask 077; set -C; printf '%s\n' "$target" > "$marker")
if ! ln -s "$target" "$link"; then unlink "$marker"; exit 1; fi
case ":$PATH:" in
    *":$bin:"*) echo "Registered $link" ;;
    *) echo "Registered $link. Add $bin to your user PATH to run it by name." ;;
esac
