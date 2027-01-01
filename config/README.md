# Config templates (not yet imported)

Place **sanitized, versioned, tested** third-party configuration templates here.

Expected categories: `alsa/`, `avahi/`, `bluealsa/`, `bluez/`, `camilladsp/`, `camillagui/`, `networkmanager/`, `netplan/`, `nginx/`, `raspberrypi/`, `shairport-sync/`, `sudoers/`, `systemd/`, `udev/`.

No live configuration files have been copied into PiPlay yet. Consult [docs/services.md](../docs/services.md). Do not add passwords, identifiers, Bluetooth bonds or unverified guessed production configurations.

A Pi-side I²S overlay source is now preserved under [overlays/](overlays/README.md), copied from the experimental upstream benchmark branch. It is **not automatically installed**.

Initial non-secret reference inputs now include [Shairport Sync settings](shairport-sync/README.md), [local-only hotspot DHCP settings](networkmanager/README.md), [ALSA loopback module](modules-load.d/README.md), and the [ESP32 I²S overlay](overlays/README.md). These are not automatically deployed or yet a complete tested installation.
