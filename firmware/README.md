# ESP32-S3 firmware integration

Separate firmware project: [esp32-audio-bridge](https://github.com/gabrielzv1233/esp32-audio-bridge).

This directory will define the firmware integration boundary and, later, a pinned dependency/submodule or imported source if appropriate. No firmware has been copied into this scaffold.

Target behavior: USB Audio Class input, I²S stream to the Pi, SPI status/commands/ACKs and ESP32-managed LED states. See [docs/hardware.md](../docs/hardware.md).
