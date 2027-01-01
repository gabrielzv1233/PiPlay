package source

import (
	"os"
	"path/filepath"
	"testing"
)

func TestManagerMode(t *testing.T) {
	dir := t.TempDir()
	modeFile := filepath.Join(dir, "source-mode")
	m := &Manager{ModeFile: modeFile}
	if got := m.Mode(); got != "" {
		t.Fatalf("missing file expected empty mode, got %q", got)
	}
	if err := os.WriteFile(modeFile, []byte("bluetooth\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := m.Mode(); got != "bluetooth" {
		t.Fatalf("Mode() = %q, want bluetooth", got)
	}
}

func TestManagerCommandArgsMatchesSudoersAllowlist(t *testing.T) {
	m := &Manager{
		SourceCtl: "/usr/local/bin/sourcectl",
		MediaCtl:  "/usr/local/bin/mediactl",
	}
	cases := []struct {
		action   string
		wantPath string
		wantArg  string
		wantOK   bool
	}{
		{"airplay", "/usr/local/bin/sourcectl", "airplay", true},
		{"bluetooth", "/usr/local/bin/sourcectl", "bluetooth", true},
		{"toggle", "/usr/local/bin/sourcectl", "toggle", true},
		{"pair", "/usr/local/bin/sourcectl", "pair", true},
		{"cancel-pair", "/usr/local/bin/sourcectl", "cancel-pair", true},
		{"reconnect", "/usr/local/bin/sourcectl", "reconnect", true},
		{"reset", "/usr/local/bin/sourcectl", "reset", true},
		{"status", "/usr/local/bin/sourcectl", "status", true},
		{"play", "/usr/local/bin/mediactl", "play", true},
		{"pause", "/usr/local/bin/mediactl", "pause", true},
		{"play-pause", "/usr/local/bin/mediactl", "toggle", true},
		{"next", "/usr/local/bin/mediactl", "next", true},
		{"previous", "/usr/local/bin/mediactl", "previous", true},
		{"usb", "", "", false},
		{"unknown", "", "", false},
	}
	for _, tc := range cases {
		path, args, ok := m.CommandArgs(tc.action)
		if ok != tc.wantOK {
			t.Errorf("%s: ok = %v, want %v", tc.action, ok, tc.wantOK)
			continue
		}
		if !ok {
			continue
		}
		if path != tc.wantPath || len(args) != 1 || args[0] != tc.wantArg {
			t.Errorf("%s: got (%q, %v), want (%q, [%q])", tc.action, path, args, tc.wantPath, tc.wantArg)
		}
	}
}
