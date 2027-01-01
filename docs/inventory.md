# Source consolidation inventory

| Component | Existing source/deployment location | PiPlay status |
| --- | --- | --- |
| Main panel | `/opt/camilla-control/`, `panel/` (`import/v8-baseline`, PR #11) | Reconciled & live-validated (draft PR) |
| Main panel service and allowlist | `camilla-control.service`, `config/sudoers.d/camilla-control-device`, `config/reference/etc/sudoers.d/camilla-control` | Reconciled & live-validated |
| EQ integration | `gabrielzv1233/CamCoreEQ` (`piplayer/`, `import/go-integration`, PR #3), live `/opt/camcoreeq/` | Reconciled & live-validated (draft PR) |
| Source manager | `/usr/local/bin/sourcectl` (`integration/bin/sourcectl`) | Imported (pre-PR #11 copy still on Pi; `install.sh` skips it) |
| Media control | `/usr/local/bin/mediactl` (`integration/bin/mediactl`) | Imported & byte-matched on live Pi |
| Bluetooth helpers | `/usr/local/lib/camilladsp/` (`integration/helpers/`) | Imported & live-validated |
| Hotspot manager | `/usr/local/bin/camilladsp-hotspot.sh` (`integration/bin/camilladsp-hotspot.sh`) | Imported & byte-matched on live Pi |
| CamillaDSP configs | `config/camilladsp/default.template.yml` | Sanitized template added (live YAML preserved) |
| CamillaDSP state | `/home/dsp/camilladsp/statefile.yml` | User runtime state, do not commit |
| Service configs | See [services.md](services.md) and [live-system-inventory.md](live-system-inventory.md) | Captured & sanitized |
| ESP32 firmware | [esp32-audio-bridge](https://github.com/gabrielzv1233/esp32-audio-bridge) | Separate development |
| SPI/I²S benchmark results | Separate experimental project | Exact results not imported |

## Import requirements

- Inspect the live installation before choosing between historical source archives.
- Preserve original service files/credentials through backups rather than committing them.
- Keep source buildable, not just ARM64 executables.
- Keep CamCoreEQ's fork separate and record exact fork version/revision.
- Import and test in reversible increments, not one giant replacement.

Phases: **document layout -> recover source/config -> build/test -> validate manual fresh-OS steps -> build installer with rollback**.
