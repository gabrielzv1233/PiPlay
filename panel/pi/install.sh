#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."

DEST=/opt/camilla-control
BACKUP="$DEST/backups/$(date +%Y%m%d-%H%M%S)"
BUILD=$(mktemp -d)
trap 'rm -rf "$BUILD"' EXIT

command -v go >/dev/null
sudo test -x "$DEST/camilla-control"
sudo test -f "$DEST/templates/index.html"
sudo test -f ../integration/helpers/control-device.py
sudo test -f /etc/sudoers.d/camilla-control
systemctl show camilla-control -p ExecStart --value | grep -Fq "$DEST/camilla-control"
/usr/bin/python3 -c 'import dbus'
CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o "$BUILD/camilla-control" pi/main.go pi/dsp.go pi/media.go
sudo visudo -cf "$PWD/pi/sudoers"

sudo install -d -m 755 "$BACKUP" /usr/local/lib/camilladsp "$DEST/live-src"
sudo cp -a "$DEST/camilla-control" "$BACKUP/camilla-control"
sudo cp -a "$DEST/templates/index.html" "$BACKUP/index.html"
for f in /usr/local/lib/camilladsp/control-device.py /etc/sudoers.d/camilla-control-device; do
    if sudo test -e "$f"; then sudo cp -a "$f" "$BACKUP/$(basename "$f")"; fi
done
printf '\nBackup: %s\n' "$BACKUP"

sudo install -o root -g root -m 755 ../integration/helpers/control-device.py /usr/local/lib/camilladsp/control-device.py
sudo install -o root -g root -m 440 pi/sudoers /etc/sudoers.d/camilla-control-device
sudo visudo -c
sudo -u camilla-control sudo -n /usr/local/lib/camilladsp/control-device.py snapshot >/dev/null
sudo install -o root -g root -m 644 pi/main.go pi/dsp.go pi/media.go "$DEST/live-src/"
sudo install -o root -g root -m 644 templates/index.html "$DEST/templates/index.html"
sudo install -o root -g root -m 755 "$BUILD/camilla-control" "$DEST/camilla-control.new"
sudo mv -f "$DEST/camilla-control.new" "$DEST/camilla-control"
sudo systemctl restart camilla-control
sleep 1
systemctl status camilla-control --no-pager -l
curl --fail --max-time 45 -sS -X POST -H 'X-Camilla-Control: 1' http://127.0.0.1:8081/control/api/status
printf '\n\nInstalled. Open http://camilladsp.local/\nBackup: %s\n' "$BACKUP"
