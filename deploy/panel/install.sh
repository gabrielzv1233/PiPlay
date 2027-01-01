#!/bin/bash
set -euo pipefail
REPO_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
PANEL_DIR="$REPO_ROOT/panel"

DEST="${PIPLAY_PANEL_DEST:-/opt/camilla-control}"
HELPER_SRC="$REPO_ROOT/integration/helpers/control-device.py"
HELPER_DEST="${PIPLAY_DEVICE_HELPER:-/usr/local/lib/camilladsp/control-device.py}"
SUDOERS_SRC="$REPO_ROOT/config/sudoers.d/camilla-control-device"
SUDOERS_DEST="/etc/sudoers.d/camilla-control-device"
SERVICE_NAME="${PIPLAY_PANEL_SERVICE:-camilla-control}"
BACKUP="$DEST/backups/$(date +%Y%m%d-%H%M%S)"
BUILD=$(mktemp -d)
trap 'rm -rf "$BUILD"' EXIT

command -v go >/dev/null
sudo test -x "$DEST/camilla-control"
sudo test -f "$DEST/templates/index.html"
test -f "$PANEL_DIR/web/index.html"
test -f "$HELPER_SRC"
test -f "$SUDOERS_SRC"
sudo test -f /etc/sudoers.d/camilla-control
systemctl show "$SERVICE_NAME" -p ExecStart --value | grep -Fq "$DEST/camilla-control"
/usr/bin/python3 -c 'import dbus'

(
    cd "$PANEL_DIR"
    CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o "$BUILD/camilla-control" ./cmd/piplayer
)
sudo visudo -cf "$SUDOERS_SRC"

sudo install -d -m 755 "$BACKUP" "$(dirname "$HELPER_DEST")" "$DEST/live-src"
sudo cp -a "$DEST/camilla-control" "$BACKUP/camilla-control"
sudo cp -a "$DEST/templates/index.html" "$BACKUP/index.html"
if sudo test -d "$DEST/live-src"; then
    sudo cp -a "$DEST/live-src" "$BACKUP/live-src"
fi
for f in "$HELPER_DEST" "$SUDOERS_DEST"; do
    if sudo test -e "$f"; then sudo cp -a "$f" "$BACKUP/$(basename "$f")"; fi
done
printf '\nBackup: %s\n' "$BACKUP"

sudo install -o root -g root -m 755 "$HELPER_SRC" "$HELPER_DEST"
sudo install -o root -g root -m 440 "$SUDOERS_SRC" "$SUDOERS_DEST"
sudo visudo -c
sudo -u camilla-control sudo -n "$HELPER_DEST" snapshot >/dev/null

sudo rm -rf "$DEST/live-src.new"
sudo install -d -m 755 "$DEST/live-src.new"
sudo cp -a "$PANEL_DIR/go.mod" "$PANEL_DIR/cmd" "$PANEL_DIR/internal" "$DEST/live-src.new/"
sudo chown -R root:root "$DEST/live-src.new"
sudo rm -rf "$DEST/live-src"
sudo mv "$DEST/live-src.new" "$DEST/live-src"

sudo install -o root -g root -m 644 "$PANEL_DIR/web/index.html" "$DEST/templates/index.html"
sudo install -o root -g root -m 755 "$BUILD/camilla-control" "$DEST/camilla-control.new"
sudo mv -f "$DEST/camilla-control.new" "$DEST/camilla-control"
sudo systemctl restart "$SERVICE_NAME"
sleep 1
systemctl status "$SERVICE_NAME" --no-pager -l
curl --fail --max-time 45 -sS -X POST -H 'X-Camilla-Control: 1' http://127.0.0.1:8081/control/api/status
printf '\n\nInstalled. Open http://camilladsp.local/\nBackup: %s\n' "$BACKUP"
