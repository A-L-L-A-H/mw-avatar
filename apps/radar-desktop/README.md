# RADAR Desktop

A native Windows desktop shell for [`apps/radar`](../radar).

## What it does

- Launches the RADAR Go daemon automatically on `127.0.0.1:8787`.
- Opens a native **WebView2** window (no browser tabs, no address bar).
- Shows the built-in RADAR web UI served by the daemon itself.
- Persists its state under:
  - Windows: `%APPDATA%\RADAR\`
- Keeps a stable session secret so login survives restarts.

## Requirements

- Windows 10/11 (WebView2 Runtime is preinstalled on most systems).
- `radar.exe` located in one of:
  - the same folder as `radar-desktop.exe`
  - `../radar/bin/radar.exe`
  - `../../apps/radar/bin/radar.exe`
  - or set `RADAR_BIN=/path/to/radar.exe`

## Build

```powershell
cd apps/radar-desktop
go build -trimpath -ldflags="-s -w -H windowsgui" -o bin/radar-desktop.exe .
```

## Run

```powershell
.\bin\radar-desktop.exe
```

## State

- UI state: `%APPDATA%\RADAR\webview-data`
- RADAR JSON state: `%APPDATA%\RADAR\radar-state.json`
- Session secret: `%APPDATA%\RADAR\session-secret.txt`
