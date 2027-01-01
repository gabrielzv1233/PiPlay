# Live Raspberry Pi System Inventory

Sanitized runtime inventory captured on `2026-12-31` CST (`2027-01-01T03:55:50Z`) from the reference Raspberry Pi 3 Model B Rev 1.2 **before** Batch 6 application deployment. All personal identifiers, Wi-Fi SSIDs, Bluetooth MACs, LAN/IPv6 addresses, hardware serial numbers, machine IDs, password hashes, Bluetooth bonds, and network secrets are redacted.

Related issues: `#4`, `#5`, `#8`, `#10`, `#12`.

## 1. Platform & Hardware

| Property | Observed Value |
| --- | --- |
| Model | Raspberry Pi 3 Model B Rev 1.2 (`Revision: a22082`, 4× Cortex-A53, 600–1200 MHz) |
| Hostname | `CamillaDSP` (`camilladsp.local` via Avahi) |
| OS / Kernel | Debian GNU/Linux 13 (`trixie`, 13.8), `6.18.65+rpt-rpi-v8` `aarch64` (`arm64`) |
| Memory / Swap | `904 MiB` RAM; `903 MiB` ZRAM swap (`/dev/zram0`, prio `100`, `lz4`) + `/var/swap` loop writeback via `rpi-swap=1.2.4` |
| Storage | `7.4 GiB` SDHC (`mmcblk0`): `p1` `512M` vfat `/boot/firmware` (`15%`), `p2` `6.9G` ext4 `/` (`60%`, `noatime`) |
| Power Status | **`throttled=0x50005`** (under-voltage active/occurred, throttled to `600 MHz`, `1.2000V`; intermittent `0x50000` at `1200 MHz`). 41 under-voltage kernel events in ~10 min on initial boot. |

## 2. Software Versions

| Component | Package / Version |
| --- | --- |
| Go | `go1.24.4 linux/arm64` (`golang-go=2:1.24~2`) |
| Python | `Python 3.13.5` (`node` absent on Pi) |
| CamillaDSP | `4.1.3 (05e9cfc)` (`/usr/local/bin/camilladsp`) |
| CamillaGUI | `camillagui_backend` (Python 3.12 aiohttp `3.13.5`) |
| Shairport Sync | `shairport-sync=4.3.7-1` |
| BlueZ / BlueALSA | `bluez=5.82-1.1+rpt2` / `bluez-alsa-utils=4.3.1-3` |
| nginx | `nginx=1.26.3-3+deb13u12` |
| NetworkManager / Netplan / dnsmasq | `network-manager=1.52.1-1+rpt4` / `netplan.io=1.1.2-7+rpt1` / `dnsmasq-base=2.91-1+deb13u2` |
| cloud-init / rpi-swap | `cloud-init=25.2-1~bpo13+1+rpt20` (disabled, not purged) / `rpi-swap=1.2.4` |

## 3. Package Categories (740 installed, 10 `rc`)

- **Core PiPlayer runtime installs**: `git`, `curl`, `wget`, `jq`, `alsa-utils`, `avahi-daemon`, `avahi-utils`, `libnss-mdns`, `shairport-sync`, `bluez-alsa-utils`, `python3-dbus`, `python3-gi`, `python3-yaml`, `nginx`, `apache2-utils`, `golang-go`.
- **Installed & purged**: `nodejs`, `npm` (10 `rc` config-file remnants remain: `fontconfig-config`, `fonts-dejavu-core`, `libgdk-pixbuf-2.0-0`, `libgl1-mesa-dri`, `luit`, `node-source-map`, `node-sprintf-js`, `node-undici`, `x11-utils`, `x11-xserver-utils`).
- **Legacy / obsolete**: `python3-flask`, `gunicorn`, `/opt/camilla-control/{app.py,main.go}`, `/usr/local/bin/sourcectl.bak`, prior source ZIPs/tarballs in user home.
- **Dev / benchmark leftovers**: `iperf3` (**`iperf3.service` enabled and listening on `*:5201`**), `stress`, `uhubctl`, `htop`, `nano`, `build-essential`, `libgpiod-dev`, `gpiod`, `pkg-config`, `libasound2-dev`, `python3-websocket`, `python3-pip`, `python3-venv`, `i2s-benchmark/`, `pi_spi_benchmark*`.
- **Unchanged stock**: `cloud-init` (disabled via `/etc/cloud/cloud-init.disabled`), `rpi-swap`, `cron`, `logrotate`, `man-db`, `e2scrub_all`, `fstrim`, `udisks2`, `apparmor`, `nftables`, `rpi-eeprom-update`, `linux-image-rpi-2712` (unused Pi 5 kernel), `rpicam-apps-lite`, `rpi-connect-lite`.

## 4. Systemd State Summary

All 14 custom units and drop-ins match `config/reference/etc/systemd/system/` verbatim.

- **Enabled & active**: `camilladsp`, `camillagui`, `camilla-control`, `camcoreeq-integration`, `camilladsp-hotspot` (`exited`), `camilla-source-boot` *(failed in Boot #0 due to `hci0` `-110`, active in subsequent boots)*, `avahi-daemon`, `bluetooth`, `NetworkManager`, `wpa_supplicant`, `nginx`, `ssh`, `cron`, `iperf3` *(dev leftover)*, `systemd-timesyncd`, `getty@tty1`.
- **Disabled (source-managed)**: `shairport-sync`, `bluealsa`, `bluealsa-aplay` (mutually exclusive via `sourcectl`).
- **Static (on-demand)**: `camilla-bt-pair` (`BindsTo=bluetooth.service bluealsa-aplay.service`, `RuntimeMaxSec=70`).
- **Disabled (intentional/stock)**: `NetworkManager-wait-online.service` (wants symlink removed), `systemd-networkd*`, `nftables`, `rsync`, `apt-listchanges.timer`, `rpi-resize`, `rpi-usb-gadget-ics`, `serial-getty@`, `ssh.socket`.
- **Masked (stock)**: `alsa-utils`, `cryptdisks`, `cryptdisks-early`, `hwclock`, `sudo`, `userconfig`.
- **Timers (9 active)**: `systemd-tmpfiles-clean`, `dpkg-db-backup`, `logrotate`, `rpi-zram-writeback`, `apt-daily`, `apt-daily-upgrade`, `man-db`, `e2scrub_all`, `fstrim`. No custom crontabs.

## 5. Networking, Boot, Audio & Logging

- **Wi-Fi concurrency**: `wlan0` (home STA, `<HOME_WIFI_SSID>`) and `ap0` (`192.168.4.1/24`, `CamillaDSP-Concurrent`, local-only DHCP via `50-local-only.conf`) run concurrently on `phy0`. CYW43430 forces `ap0` onto the active `wlan0` channel (`ch 1` observed despite `channel=11` in profile).
- **Netplan**: `/lib/netplan/00-network-manager-all.yaml` (`0600 root:root`, `renderer: NetworkManager`); `/etc/netplan/90-NM-*.yaml` is 0 bytes (`0600`).
- **Logging**: `/var/log/journal` empty — volatile journald in `/run/log/journal` (`2.9M`).
- **Kernel cmdline**: includes firmware-injected `cgroup_disable=memory` (`MemoryCurrent`/`MemoryPeak` unavailable in systemd; measure via `/proc/<pid>/smaps_rollup`).
- **Boot overlays & devices**: `dtparam=spi=on`, `dtparam=audio=on`, `dtoverlay=esp32-i2s-slave` (`/dev/spidev0.{0,1}`, `/dev/gpiomem`, `/dev/gpiochip{0,1,2}`). `esp32-i2s-slave.dts` declares `compatible = "brcm,bcm2711"` on Pi 3B (BCM2837).
- **Audio cards**: `0` `Loopback`, `1` `Headphones` (`PCM Playback Volume = 0` / `0.00 dB`, persisted), `2` `ESP32I2S` (capture only, unused in default YAML), `3` `vc4hdmi`.
- **Security exposure observed (`#4`, `#12`)**: `camilladsp` listens on `0.0.0.0:1234` (reachable on LAN, no auth); nginx requires Basic Auth on `/control/` and `/control/eq/` (`401`), redirects `/` → `302 /control/`, and proxies fallback `location /` unauthenticated to CamillaGUI (`127.0.0.1:8082`); `iperf3` listens on `*:5201`.

See [baseline-benchmarks.md](baseline-benchmarks.md) for performance measurements and [config/camilladsp/default.template.yml](../config/camilladsp/default.template.yml) for the sanitized DSP profile template.
