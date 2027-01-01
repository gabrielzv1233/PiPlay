# Feature status

**Working on reference Pi** means observed on the existing customized installation, not reproducible from this repository yet. **Prototype** means experimental, not production-integrated. **Planned** means not yet established as working.

| Subsystem | Status | Notes |
| --- | --- | --- |
| AirPlay 1 | Working on reference Pi | Shairport Sync, 44.1 kHz stereo |
| Bluetooth A2DP | Working on reference Pi | BlueZ/BlueALSA |
| Exclusive source selection | Working on reference Pi | `sourcectl`, persistent mode |
| CamillaDSP stereo processing | Working on reference Pi | ALSA loopback to analog output |
| Concurrent AP and home Wi-Fi | Working on reference Pi | `ap0` and `wlan0` |
| Main web control panel | Working on reference Pi | Go backend and web frontend |
| CamCoreEQ parametric EQ | Working on reference Pi | Separate Go integration |
| Network status on main screen | Planned | Hotspot and home Wi-Fi state |
| ESP32 SPI/I²S link | Prototype | Retested after hardware rewiring |
| USB input to DSP | Planned | Requires verified firmware and Pi-side routing |
| USB priority | Planned | Connected USB host should override wireless modes |
| SPI health/command ACK | Planned | Event-driven USB status and target 1 ms critical ACK |
| ESP32 LED status | Planned | LED control protocol not integrated |
| Clean OS installation | Not implemented | Walkthrough and installer forthcoming |

Benchmark success was described as broadly working with caveats. Exact error rates and logs have not been checked in.
