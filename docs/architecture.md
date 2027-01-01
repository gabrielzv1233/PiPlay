# System architecture

```text
AirPlay --> Shairport Sync --+
                            |
Bluetooth --> BlueALSA -----+--> ALSA loopback --> CamillaDSP --> Pi headphone/AUX
           via BlueZ

Future USB host --> ESP32-S3 USB audio --> I²S --> Pi capture --> CamillaDSP
                      ^                         |
                      +------ SPI status -------+
                                (Pi master)

Browser --> Wi-Fi hotspot/home Wi-Fi --> nginx --> main panel
                                            +--> CamCoreEQ integration
                                            +--> CamillaGUI
```

The final USB source routing and arbitration are **not yet implemented**. Do not assume the existing ALSA loopback can simply be mixed with I²S input without architectural changes.

## Reference services

| Service | Role | Existing reference |
| --- | --- | --- |
| Shairport Sync | AirPlay 1 | `hw:Loopback,0,0`, 44.1 kHz S16_LE |
| BlueZ and BlueALSA | Bluetooth A2DP | PCM stream into shared ALSA loopback |
| CamillaDSP | Audio processing | Capture `hw:Loopback,1,0`, output `plughw:Headphones,0` |
| `sourcectl` and `camilla-source-boot.service` | Source mode and reboot restoration | `/var/lib/camilladsp/source-mode` |
| `camilladsp-hotspot.service` | Concurrent local AP | NetworkManager `ap0` |
| Main panel | Go HTTP API and web UI | `camilla-control.service`, localhost:8081 |
| Custom EQ integration | Parametric EQ web UI/API | `camcoreeq-integration.service`, localhost:8080 |
| CamillaGUI | Advanced DSP administration | localhost:8082 |
| nginx | Local auth and reverse proxy | port 80, `/control/`, `/control/eq/`, `/gui/` |
| Avahi | mDNS service discovery | `.local` over supported links |

## Design rules

1. Continue using the existing CamillaDSP engine, not a new DSP implementation.
2. Retain exactly one active AirPlay or Bluetooth loopback producer under the current architecture.
3. The future USB source takes priority when an audio host is connected, with explicit and testable fallback.
4. SPI transmits control/status, not PCM. I²S transmits PCM.
5. External tools remain upstream dependencies configured through templates and systemd overrides.
6. Never commit Wi-Fi credentials, Bluetooth bonds, web auth files, or private runtime state.
7. Preserve the current working audio pipeline until new components pass explicit hardware tests.
