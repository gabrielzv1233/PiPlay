# Configuration

Configurations are separated into **authoritative deployable templates** and **verbatim machine-specific reference snapshots**. Runtime state and secrets are never committed.

## 1. Authoritative Deployable Templates (one copy each)

| Repo Path | Target Path | Notes |
| --- | --- | --- |
| `alsa/asound.conf` | `/etc/asound.conf` | Defines `pcm.camilla_bt` routing into `hw:Loopback,0,0` (44.1 kHz, `S16_LE`, stereo) |
| `camilladsp/default.template.yml` | `<USER_HOME>/camilladsp/configs/default.yml` | Sanitized CamillaDSP 4.1.3 default template (wireless loopback + `Headphones`, bypassed `Highpass`, 12 EQ bands) |
| `modules-load.d/aloop.conf` | `/etc/modules-load.d/aloop.conf` | Loads `snd-aloop` at boot |
| `networkmanager/camilladsp-hotspot.nmconnection.template` | `/etc/NetworkManager/system-connections/` (`0600`) | Sanitized concurrent AP template (no PSK/UUID; fill locally) |
| `networkmanager/dnsmasq-shared/50-local-only.conf` | `/etc/NetworkManager/dnsmasq-shared.d/50-local-only.conf` | Suppresses DHCP gateway/DNS options on local hotspot |
| `shairport-sync/shairport-sync.conf` | `/etc/shairport-sync.conf` | AirPlay 1 config template; review receiver `name` and latency offset before deploying |
| `sudoers.d/camilla-control-device` | `/etc/sudoers.d/camilla-control-device` | Least-privilege allowlist for `control-device.py` (`0440`, validate with `visudo -c`) |
| `overlays/esp32-i2s-slave.dts` | `/boot/firmware/overlays/` (compiled `.dtbo`) | Experimental I²S overlay source; not automatically installed |

## 2. Machine-Specific Reference Snapshots (`config/reference/`)

Recovered verbatim from the reference Pi 3B deployment for comparison and manual setup. **Do not apply wholesale**—contains host-specific paths (`dsp`, `/home/dsp`, `camilladsp.local`, `CamillaDSP-Concurrent`).

- `reference/boot/firmware/config.txt`
- `reference/etc/bluetooth/main.conf`
- `reference/etc/nginx/sites-available/camilladsp` (includes `/control/eq/` proxy block; note port 80 HTTP-only and unauthenticated `/` proxy noted in security review)
- `reference/etc/sudoers.d/camilla-control`
- `reference/etc/systemd/system/*` (all 14 custom units and drop-ins)

Duplicate copies of `aloop.conf`, `50-local-only.conf`, and `shairport-sync.conf` were removed from `config/reference/` during Batch 2/3 cleanup so each file has a single authoritative copy.

## 3. Runtime State & Secrets (NEVER commit)

- `/var/lib/camilladsp/source-mode` (persisted wireless source mode)
- `/home/dsp/camilladsp/statefile.yml` and `/home/dsp/camilladsp/configs/*.yml` (user DSP profiles/state)
- `/etc/nginx/camilla-control.htpasswd` (Basic Auth password hashes)
- `/var/lib/bluetooth/` (Bluetooth pairing bonds)
- `*.nmconnection` / Netplan Wi-Fi profiles (SSIDs and PSKs)

See [docs/services.md](../docs/services.md) and [docs/runtime-map.md](../docs/runtime-map.md).
