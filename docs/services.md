# External services and configuration inventory

This tracks settings managed by PiPlayer and verified against the live reference Raspberry Pi 3B in Batch 6 (see [live-system-inventory.md](live-system-inventory.md) and [baseline-benchmarks.md](baseline-benchmarks.md)).

| Component | Settings/configuration owned by PiPlay integration |
| --- | --- |
| CamillaDSP | YAML profiles, audio capture/output, sample format, WS API and startup unit |
| CamillaGUI | Backend listening port and nginx route |
| Shairport Sync | `/etc/shairport-sync.conf`, ALSA output, latency/buffer, volume and session hook |
| BlueZ | `/etc/bluetooth/main.conf`, pairing permissions and device policy |
| BlueALSA | A2DP receiver, ALSA PCM and systemd service/drop-ins |
| ALSA | `snd-aloop` module enablement, PCM/mixer definitions |
| NetworkManager | Concurrent hotspot on `ap0`, home Wi-Fi on `wlan0`, connection profiles |
| Netplan | Netplan-managed network definitions on reference Pi |
| NetworkManager dnsmasq | Local-only DHCP, no default gateway/DNS advertisement |
| Avahi | `.local` hostname, AirPlay discovery on applicable interfaces |
| nginx | Authenticated routes to main panel, EQ and CamillaGUI |
| systemd | Startup, dependencies, recovery, service users and ordering |
| sudoers | Strictly allowlisted control commands |
| Raspberry Pi boot config | SPI and I²S device-tree overlays once final drivers are verified |
| udev / permissions | Narrowly scoped device permissions as needed |
| cloud-init / wait-online | Optional safe boot optimization after install |

Reference values (not global defaults): Shairport Sync 44.1 kHz stereo S16_LE into `hw:Loopback,0,0`, offset `-1.7`s and buffer `0.2`s. DSP capture `hw:Loopback,1,0` and output `plughw:Headphones,0`. Local AP 192.168.4.1. Go backend 8081, EQ 8080 and CamillaGUI 8082 behind nginx 80.

Each eventual template must include: upstream dependency/version, target location, options to customize, secrets excluded, backup/restore instructions, syntax validation and safe reload procedure. **Do not infer a full production config from partial historical notes.**
