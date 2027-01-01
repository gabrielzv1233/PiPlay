# Source consolidation inventory

| Component | Existing source/deployment location | PiPlay status |
| --- | --- | --- |
| Main panel | `/opt/camilla-control/`, historical `camilla-control-v8` source ZIP | Not imported |
| Main panel service and allowlist | `camilla-control.service`, `/etc/sudoers.d/camilla-control` | Not imported |
| EQ integration | Historical `CamCoreEQ-integration-v0.9.18.zip`, live `/opt/camcoreeq/` | Not imported |
| Source manager | `/usr/local/bin/sourcectl` | Not imported |
| Media control | `/usr/local/bin/mediactl` | Not imported |
| Bluetooth helpers | `/usr/local/lib/camilladsp/` | Not imported |
| Hotspot manager | `/usr/local/bin/camilladsp-hotspot.sh` | Not imported |
| CamillaDSP configs | `/home/dsp/camilladsp/configs/` | Sanitized template missing |
| CamillaDSP state | `/home/dsp/camilladsp/statefile.yml` | User runtime state, do not commit |
| Service configs | See [services.md](services.md) | To capture/review/redact |
| ESP32 firmware | [esp32-audio-bridge](https://github.com/gabrielzv1233/esp32-audio-bridge) | Separate development |
| SPI/I²S benchmark results | Separate experimental project | Exact results not imported |

## Import requirements

- Inspect the live installation before choosing between historical source archives.
- Preserve original service files/credentials through backups rather than committing them.
- Keep source buildable, not just ARM64 executables.
- Keep CamCoreEQ's fork separate and record exact fork version/revision.
- Import and test in reversible increments, not one giant replacement.

Phases: **document layout -> recover source/config -> build/test -> validate manual fresh-OS steps -> build installer with rollback**.
