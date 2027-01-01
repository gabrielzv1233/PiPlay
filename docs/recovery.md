# Recovering the actual deployed Pi source

The project currently has **documentation and one verified-upstream overlay source**, not the deployed Go control panel, EQ integration or working helper implementations.

## Read-only audit first

Run on the Pi from a clone of PiPlay:

```bash
bash tools/audit-pi.sh
```

It creates a private `piplay-audit/` folder containing a system/service and file **metadata-only** listing. It does not export active configuration contents, Bluetooth pairing data, Wi-Fi secrets, systemd unit bodies or authentication hashes. Review the output before sharing.

## Second pass: manually recover source

The audit establishes which paths exist and what versions are installed. The next phase is to locate the **actual source**, including historical ZIPs, compiled Go module origins, unit definitions and deploy scripts. Never assume `/opt/camilla-control/camilla-control` can be reverse-converted into its source: compiled binaries are not a replacement for the Go files.

Candidate exact sources:
- Main web panel historical V8 source ZIP and any locally edited files after installation.
- CamCoreEQ integration v0.9.18 source ZIP and its **post-ZIP manual changes**. The public fork alone does not contain the finished integration.
- Pi scripts: `sourcectl`, `mediactl`, BT pairing/power helpers, hotspot helper and local custom units/drop-ins.
- Versioned config: CamillaDSP YAML, ALSA, nginx, Shairport Sync, BlueALSA, networking and boot overlays.

Before committing any exported source/config: inspect each file for credentials, hashes, private addresses, Wi-Fi passwords, SSIDs, API keys, Bluetooth MACs/bonds, tokens, signing data and stale paths. Treat shell scripts and unit environment variables as potentially sensitive. Redact or replace with variables while preserving a private backup.

## Import procedure

1. Create an `import/<component>` branch.
2. Track provenance: live path/archive, hash, version, recovery date and any edits relative to historical archive.
3. Commit original recovered source (with secrets removed) **before** refactoring.
4. Add reproducible tests/builds that do not require working Pi peripherals.
5. Only then reorganize internal packages and identify API seams.
6. Keep deployed system untouched until equivalent functionality is validated; provide staged migration and rollback.

No automatic ZIP extraction or deployment from untrusted/historical archives should run on the production Pi.
