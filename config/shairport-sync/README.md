# Shairport Sync configuration

`shairport-sync.conf` is the single authoritative Shairport Sync configuration template (recovered from the reference Pi running Shairport Sync 4.3.7; duplicate copy under `config/reference/` removed).

Target path: `/etc/shairport-sync.conf`.

The reference Pi uses AirPlay 1 with 44.1 kHz `S16_LE` stereo playback into `hw:Loopback,0,0`. It calls `/usr/local/bin/airplay-max-volume.sh` (from `integration/bin/airplay-max-volume.sh`) via `sessioncontrol.run_this_before_play_begins`.

Before installing on another device:
- Customize `general.name` (default `"CamillaDSP"`).
- Verify `audio_backend_latency_offset_in_seconds` (`-1.7`) and `audio_backend_buffer_desired_length_in_seconds` (`0.2`) for your audio chain.
- Confirm the installed Shairport Sync version accepts all directives and verify `hw:Loopback,0,0` exists.
- Back up any existing `/etc/shairport-sync.conf`.
