# Recovered baseline

V8 archive Pi Go files main.go, dsp.go, media.go, frontend index.html and device.py match deployed exports byte-for-byte. Original upgrade scripts are retained for reference; they require an existing installation and are not a fresh installer. Go module added for local builds.

Integration helpers and reference configs were recovered from the running Pi. Reference paths and user names remain unchanged intentionally. Do not apply wholesale. DSP YAML and statefile were not exported. The original sudoers device drop-in is available in panel/pi/sudoers. The separate CamCoreEQ integration archive belongs in its own repository; deployed generated HTML is retained there for comparison, not proof of backend binary equivalence.

Local tests: original panel GO111MODULE=off go test ./pi and EQ go test ./... passed. No Pi deployment performed.
