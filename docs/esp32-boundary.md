# ESP32 project integration boundary

PiPlay will prepare its **Pi-side** receiving and control interfaces without taking ownership of the actively developed ESP32 firmware.

## Upstream source of truth

- Repo: [esp32-audio-bridge](https://github.com/gabrielzv1233/esp32-audio-bridge)
- [Implementation and validation snapshot](https://github.com/gabrielzv1233/esp32-audio-bridge/blob/main/docs/IMPLEMENTATION_AND_VALIDATION.md)
- [USB audio root cause and validation](https://github.com/gabrielzv1233/esp32-audio-bridge/blob/usb-audio/docs/USB_AUDIO_ROOT_CAUSE_AND_VALIDATION.md)
- USB firmware design/build branch: `usb-audio`; hardware I²S overlay/diagnostics: `i2s-benchmark`; SPI stress tests: `spi-benchmark`.

## Tested versus pending

**Hardware evidence reported upstream:** Pi 3B receives I²S `S32_LE`, 24-bit PCM in 32-bit slots. Rewired synthetic I²S stress testing reported 617,678,386 verified frames without detected errors; only 96 kHz/24-bit synthetic test conditions in those runs. SPI benchmark reported sustained 11 MHz performance, but production SPI protocol starts conservatively at 250 kHz. These are not proof of all USB-to-DSP paths or bidirectional SPI correctness.

**USB implementation snapshot needs care:** the `main` implementation snapshot is older than the `usb-audio` root-cause runbook. The newer runbook describes TinyUSB patches, a 64-byte SPI frame, dedicated FreeRTOS tasks, and host unit tests, while ESP-IDF hardware qualification was still marked pending in that runbook. The accompanying user report says iPhone USB input and 44.1 kHz/24-bit capture were subsequently demonstrated. **Reconfirm the exact commit, logs, firmware state and actual observed conditions**, rather than treating different snapshots as identical.

**Pending PiPlay integration:** a Pi-side production SPI daemon/client, USB-source priority, rate-aware I²S capture switching, CamillaDSP gain/mute, panel locking/gray-out, LED state, recovery/fallback tests, and end-to-end audio integrity across all formats.

**Hardware caveat:** the ESP32-S3 DevKit can stay powered after the native USB cable is unplugged if UART USB is attached. Physical VBUS disconnect sensing is not reliable until native-port VBUS is sensed safely. Do not equate `enumerated` or a stalled stream with cable presence.

## SPI protocol (current `usb-audio` source)

Authoritative header: [`main/usb_audio_spi_ctrl.h`](https://github.com/gabrielzv1233/esp32-audio-bridge/blob/usb-audio/main/usb_audio_spi_ctrl.h).

- Pi SPI0 master ↔ ESP32-S3 slave; mode 1. ESP32 GPIO CS10, MOSI11, SCLK12, MISO13, READY9. Pi BCM 8/10/11/9/25.
- Frames: **64 bytes**, magic `CBRG` (numeric `0x43425247`), version 1, session ID, seq, ack_seq, payload, IEEE CRC32 over bytes 0–59.
- `STATUS=0x01`, `HEARTBEAT=0x02`, `SET_VOL_MUTE=0x03`, `ACK=0x04`; status includes USB state flags, sample rate, bit depth and three Q8.8 dB volume values.
- Critical ACK latency **target** ~1 ms, not a measured guarantee.
- SPI must remain control/status only; audio continues over separate I²S.

Do not build a second protocol from memory. Pin the source header revision before implementing a Go or C decoder. Verify alignment, byte order, CRC and duplicate/session handling with shared vectors and cross-language tests.

## Pi-side interface to prepare

The source manager needs a stable abstraction to represent:

```text
AudioSource: airplay | bluetooth | usb
WiredLink: disconnected | connecting | healthy | stale | unknown
USBHost: vbus_known, enumerated, suspended, streaming, rx_active, authorized
AudioFormat: sample_rate, bit_depth, channel_count, PCM slot format
Volume: master, left, right, mute (USB host command -> DSP gain, not raw PCM)
ProtocolHealth: ready, heartbeat age, sequence, CRC failures, RTT
LEDState: desired mode, transport connection, errors
```

Initial panel work can expose an *unavailable* USB state without requiring the ESP32 hardware or its service. **Do not simulate 'USB connected' in production or lock the source selector on an untrusted/ambiguous status.**

USB authority rules need a formal contract: connected/authorized host overrides wireless even while silent; failure/disconnect returns to the last wireless mode; severe SPI outage must fail safely without blindly assuming the USB cable is absent; transition audio without stale PCM or accidental jumps in DSP volume.

## Runtime separation

Production Pi runtime: a **small** SPI/USB state service or Go internal module + ALSA I²S capture integration. Pi side owns switching and DSP state. ESP32 owns USB enumeration, packet acceptance, I²S transmission and physical LED output.

Diagnostic monitor at `dspmon.swaws.dev`, soak tests and benchmark scripts **must not become required services**.

The ESP32 project can keep evolving without creating frequent PiPlay commits. Integration work should use a pinned firmware protocol revision and update deliberately after compatibility tests.
