# Dependency and packaging policy

This document separates PiPlay-owned source from upstream programs and independently maintained projects. It is **not yet a version-locked install manifest**.

| Component | Ownership | Install/update plan | Source in PiPlay? |
| --- | --- | --- | --- |
| Main control panel Go API/web UI | PiPlay | Go module built from tracked source; systemd service | **Yes, after recovery** |
| Source arbitration, media commands, BT/pairing, network helpers | PiPlay | Native helpers or Go packages; narrow privilege boundaries | **Yes, after recovery** |
| CamCoreEQ fork + existing integration | Separate custom project | Fetch **pinned tag/commit or release**, build/install as a separate service; verify checksum for archives | **No duplicate fork** |
| CamillaGUI | Upstream | Versioned release/binary or reproducible build | No |
| CamillaDSP | Upstream | Verified ARM64 release/build; version and checksum recorded | No |
| Shairport Sync | System package | APT plus PiPlay-owned config/override | No |
| BlueZ / BlueALSA | System packages | APT plus PiPlay-owned config/override | No |
| NetworkManager / Avahi / nginx / dnsmasq | System packages | APT plus templates and policy | No |
| ALSA kernel modules / DT overlays | Kernel/OS + PiPlay integration | OS support, Pi-specific documented overlays | Overlay/config only |
| ESP32-S3 firmware | [esp32-audio-bridge](https://github.com/gabrielzv1233/esp32-audio-bridge) | **Not installed or altered by initial PiPlay work** | No |
| SPI/I²S benchmark scripts | Development repo | Diagnostic-only, opt-in | No |

## CamCoreEQ integration decision

The reference v0.9.18 Go integration was previously distributed by source ZIP, **not committed to the current public CamCoreEQ fork**. We cannot honestly mark the fork downloadable as a complete dependency until we reconcile and publish the integration source or create a versioned release.

Preferred future flow:

1. Determine whether the complete integration should live in the CamCoreEQ fork or a companion repository with releases.
2. Tag its **tested** source revision and release architecture-appropriate build artifacts or build from a pinned commit.
3. PiPlay fetches that pinned version with a checksum or Git commit verification, installs to an isolated directory and configures its service/route.
4. PiPlay communicates with it via existing HTTP/WebSocket interfaces. It does not reimplement EQ math, graph rendering or preset storage.
5. Keep presets/DSP YAML/ownership stable across upgrades.

### About turning everything into a Go library

Use Go packages for **internal** PiPlay components such as system-state aggregation, USB/source arbitration, API models, protocol decoding and configuration validation. A separate EQ or CamillaGUI process does **not** need to become a library to be controlled from PiPlay. Prefer a stable HTTP/WebSocket integration or narrow service client when the process already works independently; don't create a new shared-memory/process coupling merely to remove a service.

Keep the main panel deployable as one executable where possible; only separate processes when distinct privileges, release schedules, or failure isolation justify them.

## Installer requirements (later)

- APT for OS services; Go modules (tracked `go.mod` and `go.sum`) for PiPlay code.
- Pin versions/commits; verify release checksums; detect `aarch64` and target Pi model.
- Generate files from templates only after user input is validated; never commit credentials or Wi-Fi profiles.
- Back up existing service/config files before writing; preserve EQ presets and user data.
- Idempotent install/update, stepwise validation, explicit restart boundaries and rollback.
- Source builds only for components where binary releases are unavailable or inappropriate.
