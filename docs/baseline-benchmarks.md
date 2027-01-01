# Baseline & Post-Deploy Benchmarks

Measured `2026-12-31` CST on the reference Raspberry Pi 3 Model B Rev 1.2 (Debian 13 `arm64`, `904 MiB` RAM). See issue `#8` for historical Dec 16 context.

> **Power Caveat (`throttled=0x50005`):** All runs occurred under active under-voltage (`1.2000V`, ARM throttled to `600 MHz`, intermittent `0x50000` at `1200 MHz`). Re-measure under a stable 5 V supply before claiming optimization gains.

## Boot Time Summary

| Condition | Kernel (s) | Userspace (s) | Total (s) | Wall to SSH (s) | Failed | Notes |
| --- | ---: | ---: | ---: | ---: | ---: | --- |
| Historical Dec 16 (`#8`) | 5.125 | 31.871 | 36.997 | n/a | n/a | `0x50000` |
| Initial Boot #0 (pre-deploy) | 7.642 | 42.073 | 49.716 | n/a | 1 | `hci0` `-110` timeout under UV (41 UV events) |
| Baseline Reboot #1–#3 median | 5.155 | 26.030 | 31.186 | 48.9 | 0 | Range `30.493–32.007 s` (`0x50005`, 1–2 UV events) |
| Post-Deploy Reboot (PR #11 + PR #3) | 5.173 | 24.777 | 29.951 | 55.8 | 0 | `0x50005`, 2 UV events |

Representative startup durations (`systemd-analyze blame`, overlapping — do not sum): `camilla-source-boot` `9.3–10.2 s` (30.2 s on Boot #0 failure), `NetworkManager` `9.0–9.8 s`, `rpi-resize-swap-file` `4.1–4.3 s`, `camilladsp-hotspot` `3.6–3.9 s`, `dev-mmcblk0p2.device` `3.1–3.2 s`, `e2scrub_reap` `1.6–1.7 s`, `ssh` `1.3–1.6 s`, `nginx` `1.2–1.4 s`.

Representative monotonic milestones (Reboots #2–#3): CamillaDSP prepared `17.8–18.9 s`, Avahi ready `18.3–19.5 s`, `bt-power off` done `19.8–21.0 s`, NetworkManager started `26.5–27.5 s`, `shairport-sync` started `26.7–27.7 s`, panel `:8081` / nginx / EQ `:8080` listening `28.0–29.1 s`, `ap0` active `30.5–31.2 s`, `wlan0` active `31.5–31.8 s`.

## Idle Per-Service Resource Consumption

Measured via `/proc/<pid>/smaps_rollup` (PSS/RSS) and cgroup `CPUUsageNSec` (includes child processes):

| Service | Pre-Deploy PSS (KiB) / CPU (35 s) | Post-Deploy PSS (KiB) / CPU (32 s) |
| --- | --- | --- |
| `camilla-control.service` | `11,372` / `32.5%` (1 core) | `8,568–9,504` / `30.8%` (1 core) |
| `camilladsp.service` | `6,337` / `5.9%` | `5,972` / `5.7%` |
| `shairport-sync.service` | inactive (Boot #0) | `8,989–9,038` / `1.2%` |
| `camcoreeq-integration.service` | `10,568` / `<0.1%` | `10,744` / `<0.1%` |
| `camillagui.service` | `53,402` / `0.0%` | `53,228–53,236` / `0.0%` |
| `NetworkManager.service` | `14,789` / `0.1%` | `13,434–13,492` / `0.1%` |
| `nginx.service` | `4,522` (total 5 procs) / `0.0%` | `474` (master) / `0.0%` |
| `dbus.service` | `1,916` / `0.65%` | `1,850–1,940` / `0.91%` |
| `bluetooth.service` | `3,428` / `0.06%` | `3,219–3,221` / `0.11%` |
| `avahi-daemon.service` | `964` / `0.09%` | `835–836` / `0.06%` |

System idle memory: `~707–712 MiB` available of `904 MiB`, `0` swap used, `0` OOM kills.

## Key `#8` Findings (No Optimizations Applied Yet)

1. **Power supply first**: `0x50005` throttled CPU to `600 MHz` and caused intermittent `BCM43430A1` firmware timeout (`-110`), breaking boot source restore and `/control/api/status`.
2. **`camilla-source-boot` waits ~7–8 s on `network-online.target`**: upstream `shairport-sync.service` declares `After=network.target network-online.target`, stalling `systemctl start shairport-sync` until `NetworkManager` finishes.
3. **`camilla-control` idle CPU (~31% of 1 core)**: dominated by frequent `sudo python3 control-device.py snapshot` subprocess forks (~6× CamillaDSP CPU).
4. **`rpi-resize-swap-file.service`**: ~4.1 s on every boot.

**Limitations**: automated `systemctl reboot` only (no cold power-off cycles); no active AirPlay/BT streaming load, hotspot DHCP association timing, absent-home-Wi-Fi boot test, or audible playback verification.
