# NetworkManager / local-only hotspot configuration

`dnsmasq-shared/50-local-only.conf` is the single authoritative copy (duplicate under `config/reference/` removed), intended for `/etc/NetworkManager/dnsmasq-shared.d/50-local-only.conf`. It omits DHCP router (option 3) and DNS server (option 6) advertisements so phones can keep cellular data while using the isolated Pi hotspot.

The reference Pi uses **concurrent home `wlan0` and AP `ap0`** managed through NetworkManager via `integration/bin/camilladsp-hotspot.sh`. These two interfaces share a radio and must satisfy single-radio channel constraints.

Do not commit or copy a live `.nmconnection` or Netplan Wi-Fi profile: they can include credentials, SSID details and device identifiers. This fragment alone is not a complete AP setup and should not be applied blindly on a device where NetworkManager's shared DHCP is used for other networks.
