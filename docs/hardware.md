# ESP32-S3 / Raspberry Pi 3B pinout

Last user-reported wiring on **December 31, 2026**, after physical SPI/I²S separation:

| Signal | Color | ESP32-S3 GPIO | Pi physical pin |
| --- | --- | --- | --- |
| SPI CS | Blue | 10 | 24 |
| SPI MOSI | Green | 11 | 19 |
| SPI SCLK | Yellow | 12 | 23 |
| SPI MISO | Orange | 13 | 21 |
| SPI READY | Maroon | 9 | 22 |
| I²S BCLK | White | 38 | 12 |
| I²S LRCLK | Black | 39 | 35 |
| I²S DOUT | Red | 40 | 38 |
| SPI GND | Brown | GND | 20 |
| I²S GND | Extra red | GND | 14 |

- ESP32-S3 produces I²S clocks/audio, Pi receives I²S.
- Pi is SPI master, ESP32-S3 is SPI slave.
- Logic signals are 3.3V, with shared reference grounds.
- SPI SCLK is twisted with dedicated SPI GND; I²S BCLK with dedicated I²S GND.
- SPI and I²S separately taped/bundled and GPIO connectors secured.
- I²S pins moved from ESP32 GPIO 4/5/6 to GPIO 38/39/40.
- I²S GND moved from Pi physical 39 to physical 14.

## Testing and plans

User reports that retesting broadly worked, with remaining caveats. Exact benchmark figures and error logs must be recovered before asserting integrity improvements.

Planned: USB Audio Class capture via ESP32-S3 -> I²S PCM -> Pi capture; SPI event-driven USB host detection, critical command ACK targeting 1 ms, periodic health/latency exchange, USB-state query at startup/reconnection and ESP32-driven status LED. USB should preempt wireless playback after production integration. SPI never transports audio.

The final power scheme, wired override and production LED control are not settled. Never attach a Pi 5V pin to an ESP32 3.3V logic signal.
