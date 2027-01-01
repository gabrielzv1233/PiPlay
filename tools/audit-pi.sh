#!/usr/bin/env bash
# Read-only inventory for a Raspberry Pi running the reference PiPlay stack.
# This script intentionally does NOT archive file contents, copy secrets,
# dump NetworkManager profiles, or print authentication files.
set -euo pipefail
umask 077

output_dir="${1:-./piplay-audit}"
mkdir -p -- "$output_dir"
chmod 700 -- "$output_dir"

{
  printf '%s\n' 'PiPlay read-only runtime audit'
  printf 'Collected UTC: '; date -u '+%Y-%m-%dT%H:%M:%SZ'
  printf '\nKernel / architecture:\n'
  uname -srm
  printf '\nOS release:\n'
  if [[ -r /etc/os-release ]]; then
    grep -E '^(ID|VERSION_ID|VERSION_CODENAME|PRETTY_NAME)=' /etc/os-release || true
  fi
  printf '\nPi model:\n'
  if [[ -r /proc/device-tree/model ]]; then tr -d '\0' </proc/device-tree/model; printf '\n'; fi
  printf '\nAudio devices:\n'
  if command -v arecord >/dev/null 2>&1; then arecord -l || true; fi
  if command -v aplay >/dev/null 2>&1; then aplay -l || true; fi
  printf '\nSPI device nodes (no reads):\n'
  for node in /dev/spidev* /dev/gpiochip*; do [[ -e "$node" ]] && ls -ld -- "$node"; done
  printf '\nInstalled relevant packages:\n'
  if command -v dpkg-query >/dev/null 2>&1; then
    dpkg-query -W -f='${binary:Package}\t${Version}\n' 2>/dev/null |
      grep -Ei '^(shairport-sync|bluez|bluealsa|alsa-utils|libasound|network-manager|netplan|nginx|avahi|dnsmasq|gpiod|libgpiod|device-tree-compiler)(:|\s|\t|-)' || true
  fi
  printf '\nExecutable versions (if available):\n'
  if command -v go >/dev/null 2>&1; then go version || true; fi
  if command -v camilladsp >/dev/null 2>&1; then camilladsp --version 2>&1 | head -n 3 || true; fi
  printf '\nRelevant service states (no logs or unit contents):\n'
  for unit in camilladsp.service camillagui.service camilla-control.service camcoreeq-integration.service camilla-source-boot.service camilladsp-hotspot.service camilla-bt-pair.service shairport-sync.service bluetooth.service bluealsa.service bluealsa-aplay.service NetworkManager.service avahi-daemon.service nginx.service; do
    active="$(systemctl is-active "$unit" 2>/dev/null || true)"
    enabled="$(systemctl is-enabled "$unit" 2>/dev/null || true)"
    printf '%-40s active=%-12s enabled=%s\n' "$unit" "$active" "$enabled"
  done
  printf '\nKnown file metadata (no contents):\n'
  paths=(
    /usr/local/bin/sourcectl
    /usr/local/bin/mediactl
    /usr/local/bin/camilladsp-hotspot.sh
    /usr/local/lib/camilladsp/bt-pair.py
    /usr/local/lib/camilladsp/bt-power
    /opt/camilla-control/camilla-control
    /opt/camilla-control/templates/index.html
    /opt/camcoreeq/camcoreeq
    /etc/shairport-sync.conf
    /etc/nginx/sites-available/camilladsp
    /etc/modules-load.d/aloop.conf
    /etc/systemd/system/camilla-control.service
    /etc/systemd/system/camcoreeq-integration.service
    /etc/systemd/system/camilla-source-boot.service
    /etc/systemd/system/camilladsp-hotspot.service
    /boot/firmware/overlays/esp32-i2s-slave.dtbo
  )
  for path in "${paths[@]}"; do
    if [[ -e "$path" ]]; then
      stat -c '%n | %F | bytes=%s | mode=%a | owner=%U:%G | changed=%y' -- "$path" || true
    else
      printf '%s | MISSING\n' "$path"
    fi
  done
} > "$output_dir/summary.txt" 2>&1

{
  printf '%s\n' 'Source and asset inventory (relative paths only; no file contents)'
  for base in /opt/camilla-control /opt/camcoreeq /usr/local/lib/camilladsp /home/dsp/CamCoreEQ; do
    if [[ -d "$base" ]]; then
      printf '\n%s\n' "$base"
      find "$base" -maxdepth 3 -type f -printf '%P\n' 2>/dev/null | LC_ALL=C sort | head -n 300 || true
    fi
  done
} > "$output_dir/file-list.txt"

printf 'Created %s/summary.txt and %s/file-list.txt\n' "$output_dir" "$output_dir"
printf '%s\n' 'Review the files before sharing. This tool does not read or export credentials, unit contents or config bodies.'
