# Existing Pi runtime and proposed paths

**This is a reference-system inventory, not a claim that a fresh OS has these paths.**

| Existing path / service | Role | Proposed responsibility |
| --- | --- | --- |
| `/opt/camilla-control/camilla-control` | Main Go HTTP backend | PiPlay application |
| `/opt/camilla-control/templates/index.html` | Main panel UI | PiPlay static assets |
| `/opt/camcoreeq/camcoreeq` | Separate advanced EQ backend | Pinned external dependency |
| `/opt/camcoreeq/web/` | Advanced EQ UI assets | Pinned external dependency |
| `/usr/local/bin/sourcectl` | Source arbitration and state | PiPlay source subsystem |
| `/usr/local/bin/mediactl` | Transport commands | PiPlay media subsystem |
| `/usr/local/lib/camilladsp/bt-pair.py` | Bluetooth pairing helper | PiPlay integration helper |
| `/usr/local/lib/camilladsp/bt-power` | Bluetooth adapter helper | PiPlay integration helper |
| `/usr/local/bin/camilladsp-hotspot.sh` | Concurrent hotspot creation | PiPlay network helper |
| `/home/dsp/camilladsp/configs/` | DSP profiles | External runtime user configuration |
| `/home/dsp/camilladsp/statefile.yml` | Active DSP statefile path | Preserve; do not commit runtime state |
| `/var/lib/camilladsp/source-mode` | Persisted wireless source | Preserve or explicitly migrate |
| `/etc/shairport-sync.conf` | AirPlay settings | PiPlay-generated external config |
| `/etc/nginx/sites-available/camilladsp` | Routes and auth | PiPlay-managed external config |
| `/etc/nginx/camilla-control.htpasswd` | Authentication secrets | Local secret; **never commit** |
| `/etc/systemd/system/` | Custom units and overrides | PiPlay-managed unit templates |
| `/etc/netplan/` / NM connection directories | Network profiles | OS/network user configuration; **do not copy secrets** |
| `/boot/firmware/config.txt` | Device overlays, SPI enabling | PiPlay-managed snippets after verification |
| `~/i2s-benchmark/` | Test executables and telemetry | Development-only, not production |

Proposed fresh installation paths (not yet deployed):

- `/opt/piplay/`: main application and bundled web assets.
- `/etc/piplay/`: user-editable PiPlay settings.
- `/var/lib/piplay/`: durable application state.
- `/run/piplay/`: transient locks and sockets.
- External programs keep their conventional paths and service names.

Do not rename working units or move live configs prematurely. First establish backward-compatible paths and an explicit migration with rollback.

## Recovery classification

**Track in Git:** original PiPlay Go/JS/Bash/Python source, tested custom units/drop-ins, sanitized config templates, Pi-side I²S overlay, protocol/interface definitions and release manifests.

**Download/install as dependencies:** CamillaDSP, CamillaGUI, existing CamCoreEQ integration *after it is independently released*, Shairport Sync, BlueZ, BlueALSA, nginx, NetworkManager, Avahi.

**Generate locally:** credentials, hostname/AP defaults, authentication password store, service config fragments based on user selections and per-device permission rules.

**Preserve user state:** Wi-Fi secrets, Bluetooth bond databases, CamillaDSP presets/profiles, current EQ state, DSP statefile, last selected source, locally saved client/session state.

**Exclude from runtime:** diagnostics/soak programs, benchmark servers, telemetry dashboards, captured logs and firmware flashing tools.
