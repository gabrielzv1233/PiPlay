# Main web control panel

Go backend and mobile-oriented web frontend deployed as `camilla-control` on the Pi.

## Layout

| Path | Purpose |
| --- | --- |
| `cmd/piplayer/` | Production HTTP server entry point (flags + env overrides, defaults match Pi paths) |
| `cmd/mock/` | Standalone mock development server (`go run ./cmd/mock` or `run.bat`) |
| `internal/config/` | Runtime addresses, helper paths, CLI flags, and `PIPLAY_*` environment variable overrides |
| `internal/dsp/` | CamillaDSP WebSocket client, signal peak levels, and audio metadata |
| `internal/media/` | Single background media sampler, metadata retention, and position cache (`cache_test.go`) |
| `internal/source/` | Source mode reader, allowlisted `sudo -n` helper runner, and future `usb` source boundary types |
| `internal/system/` | Linux `/proc` and `/sys` host metrics (CPU, memory, temperature, uptime) |
| `internal/server/` | HTTP mux (`/control/`, `/control/eq/`, `/control/api/*`), auth header check, MAC validation, tests |
| `web/` | Canonical `index.html` and embedded asset accessor (`assets.go`) used by the mock server |

## Toolchain & Commands

Requires **Go 1.24+** (no external Go module dependencies). Run from `panel/`:

```bash
go test -v ./...
go vet ./...
go run ./cmd/mock
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags='-s -w' -o bin/camilla-control ./cmd/piplayer
```

## Preserved Behavior

- Source switching (AirPlay / Bluetooth), Bluetooth pairing/device management, and transport controls.
- Media caching, metadata retention across brief pauses/missing players, and visibility-aware polling.
- Same-origin/header (`X-Camilla-Control: 1`) POST validation and strict Bluetooth MAC regex validation.
- Configurable paths retain backward compatibility with the current Pi deployment (`/opt/camilla-control/templates/index.html`, `/var/lib/camilladsp/source-mode`, `127.0.0.1:8081`, `127.0.0.1:1234`, `/usr/local/bin/{sourcectl,mediactl}`, `/usr/local/lib/camilladsp/control-device.py`).

Advanced EQ lives in the separate `gabrielzv1233/CamCoreEQ` repository (`piplayer/`). Future additions (ESP32 SPI/USB arbitration, home Wi-Fi controls, power diagnostics) are tracked in GitHub issues and not yet implemented.
