# Deployment scripts

A full fresh-OS installer is **not** implemented yet (tracked in issue #10).

## Existing Panel Upgrade & Rollback Scripts (`deploy/panel/`)

Relocated from `panel/pi/` during Batch 2/3 cleanup. These scripts require an existing `camilla-control` installation on the Raspberry Pi and are **not** a fresh installer:

- `deploy/panel/install.sh` — builds `./cmd/piplayer` from `panel/`, validates `config/sudoers.d/camilla-control-device` with `visudo -cf`, backs up the running binary, template, `live-src/`, helper, and sudoers file, installs updates, restarts `camilla-control`, and probes `/control/api/status`.
- `deploy/panel/rollback.sh` — restores a timestamped backup directory under `/opt/camilla-control/backups/TIMESTAMP` (including binary, HTML template, `live-src/`, `control-device.py`, and sudoers), validates sudoers with `visudo -c`, and restarts `camilla-control`.

Both scripts support optional environment overrides (`PIPLAY_PANEL_DEST`, `PIPLAY_DEVICE_HELPER`, `PIPLAY_PANEL_SERVICE`) defaulting to the current Pi deployment paths.
