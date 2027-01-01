# Shairport Sync reference configuration

`shairport-sync.reference.conf` is a **recorded reference configuration**, not a validated portable template or an installer-managed file.

The reference Pi uses AirPlay 1 with Shairport Sync 4.3.7 and 44.1 kHz S16_LE stereo playback into ALSA loopback. `/usr/local/bin/airplay-max-volume.sh` is a **PiPlay-owned helper not yet imported** and is required if enabling that `sessioncontrol` hook. The sample also includes an observed -1.7s latency offset and 0.2s desired buffer, which should not be described as generally optimal.

Before using, recover/compare the *currently deployed* `/etc/shairport-sync.conf`, validate config with the installed Shairport Sync version, verify ALSA PCM exists, and preserve a backup. The receiver name should be configurable rather than permanently set to the reference hostname. Shairport Sync must only be active in the corresponding selected wireless mode.
