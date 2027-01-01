# PiPlay

**A Raspberry Pi-powered wireless audio receiver and DSP controller, developed with car audio in mind.**

PiPlay is an in-progress project built around a Raspberry Pi 3 Model B. It receives audio over **AirPlay** or **Bluetooth**, provides a local Wi-Fi hotspot for use away from home, routes playback through **CamillaDSP**, and provides a compact web control panel plus a dedicated EQ interface based on a custom [CamCoreEQ fork](https://github.com/gabrielzv1233/CamCoreEQ).

The goal is a configurable headless receiver that can connect to a car stereo through AUX. It can also work outside a car with a suitable audio output.

> **Active development, not yet a turnkey installation.** The original implementation runs on the author's Pi. This repository is being organized around its architecture, source, configuration and documentation. The current checked-in scaffold is **not** a complete reproduction of the running setup.

## Features

| Feature | Status | Notes |
| --- | --- | --- |
| AirPlay 1 receiver | Working on reference Pi | Shairport Sync |
| Bluetooth A2DP receiver | Working on reference Pi | BlueZ + BlueALSA |
| AirPlay/Bluetooth source switching | Working on reference Pi | One active producer at a time |
| Local Wi-Fi hotspot and home Wi-Fi | Working on reference Pi | Concurrent `ap0` and `wlan0` |
| CamillaDSP processing | Working on reference Pi | ALSA loopback and stereo EQ |
| Compact web controls | Working on reference Pi | Custom Go backend/web frontend |
| Advanced parametric EQ | Working on reference Pi | Custom CamCoreEQ integration |
| ESP32-S3 SPI/I²S connection | Tested prototype | Separate firmware and hardware experiments |
| ESP32 USB audio input | Planned | Wired USB input should take priority |
| ESP32-driven status LED | Planned | SPI status/control integration |
| Fresh Pi OS setup walkthrough | In preparation | Installer comes later |

## Hardware

- Raspberry Pi 3 Model B running 64-bit Raspberry Pi OS Lite (reference Pi is Debian 13 based).
- Pi's analog audio output into a car's AUX input for the initial setup.
- Optional ESP32-S3 audio bridge under development, with I²S audio and SPI control. See [hardware details](docs/hardware.md).
- No display or graphical desktop required.

## Conceptual architecture

```text
AirPlay -> Shairport Sync --------+
                                 |
Bluetooth -> BlueZ / BlueALSA ---+--> ALSA loopback --> CamillaDSP --> AUX
                                 
USB host -> ESP32-S3 -> I²S -> Pi audio capture -> CamillaDSP (future)
                  ^
                  +--- SPI control/status from Pi (future integration)

Phone/browser -> hotspot / home Wi-Fi -> nginx
                                       +-> main control panel
                                       +-> CamCoreEQ interface
                                       +-> CamillaGUI
```

The USB path is **planned**, not a production-deployed audio source. SPI carries control/status only, not audio.

## Repository layout

| Path | Purpose |
| --- | --- |
| [docs/](docs/README.md) | Architecture, feature tracking, wiring, services and setup |
| [config/](config/README.md) | Sanitized external-service configuration templates, to be recovered |
| [panel/](panel/README.md) | Main Go/web control panel source, to be imported |
| [integration/](integration/README.md) | Pi-side source management and integration helpers |
| [firmware/](firmware/README.md) | ESP32 bridge integration and link to its independent repository |
| [benchmarks/](benchmarks/README.md) | I²S/SPI testing and result archives |
| [deploy/](deploy/README.md) | Future reproducible installation/upgrade/rollback |

## Getting started

There is **no supported one-command installer yet**. The eventual supported entry point is a fresh, 64-bit Raspberry Pi OS Lite image with SSH enabled, followed by a [guided manual setup](docs/setup.md). That guide is currently an **outline** and is not sufficient to reproduce the system until the source and config files are imported.

## External projects

PiPlay integrates [CamillaDSP](https://github.com/HEnquist/camilladsp), Shairport Sync, BlueZ, BlueALSA, CamillaGUI, NetworkManager, Avahi and nginx. We should version and document their configuration, not fork or embed their upstream code.

The custom [CamCoreEQ](https://github.com/gabrielzv1233/CamCoreEQ) fork remains separate. Its Pi-specific integration source still needs consolidation.

## Naming

**PiPlay** is a working name. A car-audio-focused name can be chosen later, before user-facing package names, hostname defaults or install paths are standardized. Avoid prematurely renaming the currently working Pi services.

See the [feature status](docs/features.md) and [deployment inventory](docs/inventory.md) for what is working, still missing from GitHub, or planned.

## Preparing for source consolidation

The Pi runtime [ownership map](docs/runtime-map.md) separates PiPlay code from third-party dependencies, generated configuration and user state. [Dependency policy](docs/dependencies.md) describes how the separately maintained CamCoreEQ integration should be fetched at a pinned release rather than copied into PiPlay. [Source recovery](docs/recovery.md) includes a read-only audit script for the reference Pi, while the [ESP32 boundary](docs/esp32-boundary.md) documents the protocol without changing the actively developed firmware.
