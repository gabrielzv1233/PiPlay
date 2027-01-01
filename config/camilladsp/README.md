# CamillaDSP configuration templates

`default.template.yml` is a sanitized snapshot of the verified reference Pi 3B DSP profile (`CamillaDSP 4.1.3`). Never commit live user profiles, `statefile.yml`, or personal EQ presets.

## Reference Signal Path

- **Capture**: Shairport Sync and BlueALSA (`pcm.camilla_bt`) write `44100 Hz` stereo `S16_LE` to `hw:Loopback,0,0`; CamillaDSP captures from `hw:Loopback,1,0`.
- **Playback**: `plughw:Headphones,0` (`S16_LE`, `44100 Hz`, stereo).
- **Analog Mixer**: `bcm2835 Headphones` `PCM Playback Volume` set to `0` (`0.00 dB`, persisted in `/var/lib/alsa/asound.state`).
- **Statefile**: `<USER_HOME>/camilladsp/statefile.yml` (`0664`, owned by the CamillaDSP service user) stores `config_path`, `mute`, and `volume` arrays (5 entries on the reference Pi).

## Ownership & Safe Writes

- **CamCoreEQ** owns the `preamp` stage gain and the managed stereo EQ stage (`Bass`, `Treble`, `EQ_<Hz>Hz`, `camcoreeq_<n>`).
- **CamillaDSP / CamillaGUI** own device routing, sample rate, mixers, processors, and unmanaged filter stages (such as the bypassed `70 Hz` `Highpass` stage).
- **CamillaDSP YAML persistence**: CamCoreEQ validates candidates via `ValidateConfigJson`, enforces revision/disk-revision optimistic concurrency (`409 Conflict`), and writes atomically while preserving file ownership/permissions (`0664` on reference Pi).
- **Future USB input (`#9`)**: `hw:CARD=ESP32I2S,DEV=0` (`S32_LE` carrying 24-bit PCM) is present via `esp32-i2s-slave` overlay on the reference Pi but is **not** part of the default wireless template.
