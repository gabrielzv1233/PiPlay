# Pi-side custom integration

PiPlayer-owned source arbitration and helper scripts installed on the Raspberry Pi.

## Layout

| Path | Runtime Destination | Mode | Purpose |
| --- | --- | --- | --- |
| `bin/sourcectl` | `/usr/local/bin/sourcectl` | `0755` | Exclusive AirPlay/Bluetooth mode switching, pairing, reconnect, status (supports `PIPLAY_SOURCE_MODE`, `PIPLAY_LOCK_FILE`, `PIPLAY_HELPER_DIR`) |
| `bin/mediactl` | `/usr/local/bin/mediactl` | `0755` | D-Bus transport controls for Shairport Sync and BlueZ `MediaPlayer1` |
| `bin/airplay-max-volume.sh` | `/usr/local/bin/airplay-max-volume.sh` | `0755` | Shairport Sync `sessioncontrol` hook keeping AirPlay volume pinned at 0 dB |
| `bin/camilladsp-hotspot.sh` | `/usr/local/bin/camilladsp-hotspot.sh` | `0755` | Concurrent `ap0` hotspot creation via `iw` + NetworkManager (`CamillaDSP-Concurrent`) |
| `helpers/control-device.py` | `/usr/local/lib/camilladsp/control-device.py` | `0755` | D-Bus media snapshot and paired A2DP device actions (supports `PIPLAY_SOURCE_MODE`) |
| `helpers/bt-power` | `/usr/local/lib/camilladsp/bt-power` | `0755` | BlueZ adapter power toggle via `busctl` |
| `helpers/bt-pair.py` | `/usr/local/lib/camilladsp/bt-pair.py` | `0644` | Pairing agent and pairing reset helper (invoked via `/usr/bin/python3`) |

All scripts preserve functional source switching and ALSA loopback exclusivity. Future ESP32 SPI/USB arbitration will integrate alongside these helpers without duplicating EQ logic.
