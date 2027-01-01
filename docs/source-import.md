# Recovered baseline

V8 archive Pi Go files main.go, dsp.go, media.go, frontend index.html and device.py match deployed exports byte-for-byte. Original upgrade scripts are retained for reference; they require an existing installation and are not a fresh installer. Go module `panel/go.mod` (`go 1.24`, no external dependencies) was added for local builds. `panel/pi/install.sh` references the canonical `../integration/helpers/control-device.py` path (moved from `pi/device.py` in the V8 archive layout).

Integration helpers and reference configs were recovered from the running Pi. Reference paths and user names remain unchanged intentionally. Do not apply wholesale. DSP YAML and statefile were not exported. The original sudoers device drop-in is available in `panel/pi/sudoers`. Executable shell/helper scripts are committed with mode `100755` (`bt-pair.py` stays `100644` to match the Pi). The separate CamCoreEQ integration archive belongs in `gabrielzv1233/CamCoreEQ` (`piplayer/`); generated `web/index.html` is gitignored there and reproduced by `piplayer/prepare.py` against upstream blob `b2ae46931e17afd44c89cfe226fab3f13abc298e`.

Local tests: `go test ./...` in `panel/` (with `panel/go.mod`) and `go vet ./...` pass; Windows and Linux ARM64 builds succeed. No Pi deployment performed.
