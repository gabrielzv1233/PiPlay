#!/bin/bash
set -euo pipefail
BACKUP=${1:?Usage: bash deploy/panel/rollback.sh /opt/camilla-control/backups/TIMESTAMP}
DEST="${PIPLAY_PANEL_DEST:-/opt/camilla-control}"
HELPER_DEST="${PIPLAY_DEVICE_HELPER:-/usr/local/lib/camilladsp/control-device.py}"
SUDOERS_DEST="/etc/sudoers.d/camilla-control-device"
SERVICE_NAME="${PIPLAY_PANEL_SERVICE:-camilla-control}"
HEALTH_URL="http://127.0.0.1:8081/control/api/status"

case "$BACKUP" in
    *..*) echo 'Invalid backup directory (path traversal rejected)' >&2; exit 1 ;;
    "$DEST"/backups/*) ;;
    *) echo 'Invalid backup directory' >&2; exit 1 ;;
esac

sudo test -f "$BACKUP/camilla-control"
sudo test -f "$BACKUP/index.html"
sudo test -d "$DEST/templates"

if sudo test -f "$BACKUP/camilla-control-device"; then
    sudo visudo -cf "$BACKUP/camilla-control-device"
fi

sudo install -o root -g root -m 644 "$BACKUP/index.html" "$DEST/templates/index.html"
if sudo test -d "$BACKUP/live-src"; then
    sudo rm -rf "$DEST/live-src.rollback"
    sudo cp -a "$BACKUP/live-src" "$DEST/live-src.rollback"
    sudo rm -rf "$DEST/live-src"
    sudo mv "$DEST/live-src.rollback" "$DEST/live-src"
fi
if sudo test -f "$BACKUP/control-device.py"; then
    sudo install -o root -g root -m 755 "$BACKUP/control-device.py" "$HELPER_DEST"
else
    sudo rm -f "$HELPER_DEST"
fi
if sudo test -f "$BACKUP/camilla-control-device"; then
    sudo install -o root -g root -m 440 "$BACKUP/camilla-control-device" "$SUDOERS_DEST"
else
    sudo rm -f "$SUDOERS_DEST"
fi
sudo visudo -c
sudo install -o root -g root -m 755 "$BACKUP/camilla-control" "$DEST/camilla-control.rollback"
sudo mv -f "$DEST/camilla-control.rollback" "$DEST/camilla-control"

if ! sudo systemctl restart "$SERVICE_NAME"; then
    echo "Service restart failed during rollback." >&2
    systemctl status "$SERVICE_NAME" --no-pager -l || true
    exit 1
fi

health_ok=0
for _ in $(seq 1 10); do
    if sudo systemctl is-active --quiet "$SERVICE_NAME" && curl --fail --max-time 15 -sS -X POST -H 'X-Camilla-Control: 1' "$HEALTH_URL" >/dev/null 2>&1; then
        health_ok=1
        break
    fi
    sleep 1
done
if [ "$health_ok" -ne 1 ]; then
    echo "Health check failed after rollback restart." >&2
    systemctl status "$SERVICE_NAME" --no-pager -l || true
    exit 1
fi

systemctl status "$SERVICE_NAME" --no-pager -l
echo "Rolled back to $BACKUP"
