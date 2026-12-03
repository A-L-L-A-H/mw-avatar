#!/usr/bin/env bash
# Packages the RADAR desktop app for the current OS target.
#
# The Wails shell launches a separate `radar` daemon binary, so a packaged app is only
# runnable when both executables sit in the same directory. This script is the single
# supported packaging path: it builds the UI package, the daemon, and the desktop shell,
# then places radar.exe beside radar-desktop.exe in the Wails output directory.
set -euo pipefail

RADAR_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ROOT="$(cd "$RADAR_DIR/../.." && pwd)"
OUT_DIR="$RADAR_DIR/cmd/radar-desktop/build/bin"

cd "$ROOT"
bun run --filter @avatar/ui build

cd "$RADAR_DIR"
mkdir -p bin
go build -trimpath -ldflags="-s -w" -o bin/radar.exe ./cmd/radar

cd "$RADAR_DIR/cmd/radar-desktop"
wails build -clean

cp "$RADAR_DIR/bin/radar.exe" "$OUT_DIR/radar.exe"

for required in radar-desktop.exe radar.exe; do
	if [[ ! -f "$OUT_DIR/$required" ]]; then
		echo "packaging failed: $OUT_DIR/$required is missing" >&2
		exit 1
	fi
done

printf 'Packaged: %s\n' "$OUT_DIR"
