# NetworkManager / local-only hotspot reference

`dnsmasq-shared/50-local-only.conf` is a documented, **known reference fragment**, intended for `/etc/NetworkManager/dnsmasq-shared.d/50-local-only.conf`. It omits DHCP router (option 3) and DNS server (option 6) advertisements so phones can keep cellular data while using the isolated Pi hotspot.

The reference Pi uses **concurrent home `wlan0` and AP `ap0`** managed through NetworkManager. A custom hotspot helper creates `ap0` using `iw` and activates a NetworkManager connection. These two interfaces share a radio and must satisfy single-radio channel constraints.

Do not commit or copy a live `.nmconnection` or Netplan Wi-Fi profile: they can include credentials, SSID details and device identifiers. A future manual setup/installer should ask for parameters and create profiles locally, include safe rollback for home Wi-Fi changes, avoid disconnecting the hotspot in the middle of configuration, and test away from the home router.

This fragment alone is **not** a complete AP setup and should not be applied blindly on a device where NetworkManager's shared DHCP is used for other networks.
