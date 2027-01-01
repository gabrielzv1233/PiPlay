# Raspberry Pi OS Lite setup (planned walkthrough)

**This is a staged outline, not yet a validated set of installation commands.**

1. Flash **Raspberry Pi OS Lite (64-bit)** to the SD card with Raspberry Pi Imager. The reference hardware is a Pi 3 Model B; the reference OS is Debian 13 based.
2. Configure a unique username, hostname, SSH and home Wi-Fi in Imager. Use your own credentials.
3. Boot headlessly, connect over SSH, confirm OS/CPU architecture and update packages.
4. Check audio output with `aplay -l`, `aplay -L`, `amixer`, and establish a known-good analog output.
5. Install and verify CamillaDSP and the ALSA loopback module.
6. Configure Shairport Sync and validate AirPlay playback through the DSP.
7. Configure BlueZ/BlueALSA and verify mutually exclusive source switching.
8. Configure NetworkManager's concurrent `wlan0` + `ap0` modes, local-only DHCP and Avahi discovery.
9. Import/build the PiPlay main panel and CamCoreEQ integration after source recovery; configure authenticated nginx routes.
10. Optionally connect the ESP32-S3, validate I²S and SPI, then enable production USB input only after firmware and Pi capture routing are tested.
11. Perform cold-boot tests, source switching tests, Wi-Fi recovery tests, and preserve a backup of working configs.

**Not yet provided:** exact sanitized configuration templates, version-pinned binaries/packages, complete source, repeatable commands, testing evidence, and rollback. Refer to [inventory.md](inventory.md).
