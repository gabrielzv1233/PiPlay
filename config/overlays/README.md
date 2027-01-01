# Raspberry Pi audio overlays

`esp32-i2s-slave.dts` was copied **without changes** from [esp32-audio-bridge, `i2s-benchmark` branch, `diagnostics/i2s/pi/esp32-i2s-slave.dts`](https://github.com/gabrielzv1233/esp32-audio-bridge/blob/i2s-benchmark/diagnostics/i2s/pi/esp32-i2s-slave.dts), observed on December 31, 2026.

This is a **Pi-side kernel configuration input**, not ESP32 firmware or a production-integrated receiver.

- Proven test target: Raspberry Pi 3 Model B, Debian 13 ARM64. The source currently declares `compatible = "brcm,bcm2711"`, even though Pi 3B uses BCM2837. That discrepancy must be investigated before claiming cross-image compatibility. **Do not silently modify the copied tested baseline.**
- Expected device after manual installation/reboot: `hw:CARD=ESP32I2S,DEV=0` (capture).
- Pi I²S receiver, ESP32-S3 clock master, Philips stereo 32-bit slots; 24-bit audio in `S32_LE` samples.
- Not a capture source for the currently running CamillaDSP service by default; switching to it requires a separate tested routing/configuration update.
- This copy is intentionally not auto-installed. The benchmark branch's `install.sh` is a **development utility**, not a production installer.
- Pi-side SPI0, pin permissions, and READY GPIO are separate from this I²S overlay.

Potential manual compilation for a controlled test:

```bash
dtc -@ -I dts -O dtb -o /tmp/esp32-i2s-slave.dtbo config/overlays/esp32-i2s-slave.dts
```

Do not change `/boot/firmware/config.txt` or deploy the compiled overlay until boot configuration, power and audio fallbacks are backed up and verified. Production installation will require an idempotent, reversible procedure with a post-reboot capture test.
