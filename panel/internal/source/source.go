package source

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// AudioSource identifies an audio input mode managed by PiPlayer.
// SourceUSB is reserved for future ESP32-S3 SPI/I2S integration and is not
// activated by the current wireless receiver runtime.
type AudioSource string

const (
	SourceAirPlay   AudioSource = "airplay"
	SourceBluetooth AudioSource = "bluetooth"
	SourceUSB       AudioSource = "usb"
)

// Runner executes a privileged, allowlisted Pi helper binary with explicit arguments.
type Runner interface {
	Run(path string, args ...string) (string, error)
}

// SudoRunner executes allowlisted helpers via sudo -n with a bounded timeout.
type SudoRunner struct {
	SudoPath string
	Timeout  time.Duration
}

// NewSudoRunner returns a SudoRunner using sudoPath and a 60s default timeout.
func NewSudoRunner(sudoPath string) *SudoRunner {
	if sudoPath == "" {
		sudoPath = "/usr/bin/sudo"
	}
	return &SudoRunner{
		SudoPath: sudoPath,
		Timeout:  60 * time.Second,
	}
}

// Run invokes sudo -n path args... without a shell.
func (r *SudoRunner) Run(path string, args ...string) (string, error) {
	timeout := r.Timeout
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, r.SudoPath, append([]string{"-n", path}, args...)...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, e := cmd.Output()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if e != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(string(out))
		}
		return "", fmt.Errorf("%v: %s", e, msg)
	}
	return strings.TrimSpace(string(out)), nil
}

// Manager provides access to the persisted source mode and helper paths.
// Future ESP32/USB source arbitration can attach behind this boundary without
// coupling HTTP handlers directly to hardware transports.
type Manager struct {
	ModeFile     string
	SourceCtl    string
	MediaCtl     string
	DeviceHelper string
	Runner       Runner
}

// Mode reads the persisted wireless source mode ("airplay" or "bluetooth").
func (m *Manager) Mode() string {
	b, _ := os.ReadFile(m.ModeFile)
	return strings.TrimSpace(string(b))
}

// CommandArgs maps an API action name to its allowlisted helper path and arguments.
func (m *Manager) CommandArgs(action string) (string, []string, bool) {
	switch action {
	case "airplay", "bluetooth", "toggle", "pair", "cancel-pair", "reconnect", "reset", "status":
		return m.SourceCtl, []string{action}, true
	case "play", "pause", "next", "previous":
		return m.MediaCtl, []string{action}, true
	case "play-pause":
		return m.MediaCtl, []string{"toggle"}, true
	default:
		return "", nil, false
	}
}
