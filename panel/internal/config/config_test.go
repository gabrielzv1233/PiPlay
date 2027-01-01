package config

import (
	"flag"
	"testing"
)

func TestDefaultsMatchPiDeployment(t *testing.T) {
	for _, k := range []string{
		"PIPLAY_LISTEN",
		"PIPLAY_DSP_ADDR",
		"PIPLAY_TEMPLATE",
		"PIPLAY_SOURCE_MODE",
		"PIPLAY_SOURCECTL",
		"PIPLAY_MEDIACTL",
		"PIPLAY_DEVICE_HELPER",
		"PIPLAY_SUDO",
	} {
		t.Setenv(k, "")
	}
	cfg := Defaults()
	checks := []struct {
		name, got, want string
	}{
		{"ListenAddr", cfg.ListenAddr, "127.0.0.1:8081"},
		{"DSPAddr", cfg.DSPAddr, "127.0.0.1:1234"},
		{"TemplatePath", cfg.TemplatePath, "/opt/camilla-control/templates/index.html"},
		{"SourceMode", cfg.SourceMode, "/var/lib/camilladsp/source-mode"},
		{"SourceCtl", cfg.SourceCtl, "/usr/local/bin/sourcectl"},
		{"MediaCtl", cfg.MediaCtl, "/usr/local/bin/mediactl"},
		{"DeviceHelper", cfg.DeviceHelper, "/usr/local/lib/camilladsp/control-device.py"},
		{"SudoPath", cfg.SudoPath, "/usr/bin/sudo"},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q", c.name, c.got, c.want)
		}
	}
}

func TestEnvAndFlagOverrides(t *testing.T) {
	t.Setenv("PIPLAY_LISTEN", "127.0.0.1:18081")
	t.Setenv("PIPLAY_DSP_ADDR", "127.0.0.1:11234")
	t.Setenv("PIPLAY_SOURCE_MODE", "/tmp/test-source-mode")
	cfg := Defaults()
	if cfg.ListenAddr != "127.0.0.1:18081" || cfg.DSPAddr != "127.0.0.1:11234" || cfg.SourceMode != "/tmp/test-source-mode" {
		t.Fatalf("unexpected env overrides: %+v", cfg)
	}
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	cfg.BindFlags(fs)
	if err := fs.Parse([]string{"-listen", "127.0.0.1:28081", "-dsp", "127.0.0.1:21234"}); err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddr != "127.0.0.1:28081" || cfg.DSPAddr != "127.0.0.1:21234" {
		t.Fatalf("flags did not override env: %+v", cfg)
	}
	if cfg.SourceMode != "/tmp/test-source-mode" {
		t.Fatalf("unset flag clobbered env value: %q", cfg.SourceMode)
	}
}
