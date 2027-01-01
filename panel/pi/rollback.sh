#!/bin/bash
set -euo pipefail
BACKUP=${1:?Usage: bash pi/rollback.sh /opt/camilla-control/backups/TIMESTAMP}
DEST=/opt/camilla-control
case "$BACKUP" in "$DEST"/backups/*) ;; *) echo 'Invalid backup directory' >&2; exit 1 ;; esac
sudo test -f "$BACKUP/camilla-control"
sudo test -f "$BACKUP/index.html"
sudo install -o root -g root -m 755 "$BACKUP/camilla-control" "$DEST/camilla-control.rollback"
sudo mv -f "$DEST/camilla-control.rollback" "$DEST/camilla-control"
sudo install -o root -g root -m 644 "$BACKUP/index.html" "$DEST/templates/index.html"
if sudo test -f "$BACKUP/control-device.py"; then
    sudo install -o root -g root -m 755 "$BACKUP/control-device.py" /usr/local/lib/camilladsp/control-device.py
else
    sudo rm -f /usr/local/lib/camilladsp/control-device.py
fi
if sudo test -f "$BACKUP/camilla-control-device"; then
    sudo install -o root -g root -m 440 "$BACKUP/camilla-control-device" /etc/sudoers.d/camilla-control-device
else
    sudo rm -f /etc/sudoers.d/camilla-control-device
fi
sudo visudo -c
sudo systemctl restart camilla-control
systemctl status camilla-control --no-pager -l
