# ALSA kernel module

`aloop.conf` is the single authoritative copy declaring the `snd-aloop` module used by the reference Pi (duplicate copy under `config/reference/` removed). Target installation path: `/etc/modules-load.d/aloop.conf`.

The presence of the module does not guarantee the expected loopback device indices. Confirm with `aplay -l`, `arecord -l` and `aplay -L`. Existing source configuration depends on `hw:Loopback,0,0` (playback) / `hw:Loopback,1,0` (DSP capture). Keep the actual DSP configuration pinned to the devices verified after boot.
