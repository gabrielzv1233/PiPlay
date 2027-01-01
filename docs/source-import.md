# Recovered baseline & cleanup notes

## Batch 1: Source Import & Reconciliation

V8 archive Pi Go files (`main.go`, `dsp.go`, `media.go`), frontend `index.html`, and `control-device.py` (`device.py`) matched deployed Pi exports byte-for-byte. Integration helpers and reference configs were recovered from the running Pi (`piplay-recovery.tar.gz`). DSP YAML profiles, `statefile.yml`, and credentials were intentionally excluded.

Executable shell/helper scripts are committed with Git mode `100755` (`integration/helpers/bt-pair.py` stays `100644` to match Pi metadata). The separate CamCoreEQ integration lives in `gabrielzv1233/CamCoreEQ` (`piplayer/`); generated `web/index.html` is gitignored there and reproduced by `piplayer/prepare.py` against upstream blob `b2ae46931e17afd44c89cfe226fab3f13abc298e`.

## Batches 2 & 3: Structural Cleanup

- Separated mock server (`panel/cmd/mock/`) from production server (`panel/cmd/piplayer/`) with Go packages under `panel/internal/{config,dsp,media,source,system,server}` and web assets under `panel/web/`.
- Made runtime paths and addresses configurable via CLI flags and `PIPLAY_*` environment variables while retaining current Pi defaults.
- Relocated `install.sh` and `rollback.sh` to `deploy/panel/` and sudoers to `config/sudoers.d/camilla-control-device`.
- Consolidated duplicate `aloop.conf`, `50-local-only.conf`, and `shairport-sync.conf` copies into single authoritative templates under `config/`.
- Added `.gitattributes` for consistent LF line endings (CRLF for `.bat`/`.ps1`) and updated `.gitignore` for build artifacts.
- Preserved all existing runtime behavior, authentication headers, caching/polling semantics, and Pi compatibility.

## Toolchain & Validation

- Go **1.24+** (no external Go dependencies in `panel/go.mod`).
- Python 3 (with `python3-dbus` on the Pi runtime).
- `bash` for shell scripts and deploy tooling.

```bash
cd panel
go test -v ./...
go vet ./...
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags='-s -w' -o bin/camilla-control ./cmd/piplayer
```

Cross-compilation does not replace Linux/Pi runtime verification (D-Bus, BlueZ, Shairport Sync, ALSA, `visudo -c`, systemd).
