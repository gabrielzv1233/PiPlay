package config

import (
	"flag"
	"os"
)

// Default runtime paths matching the existing Raspberry Pi deployment.
const (
	DefaultListenAddr   = "127.0.0.1:8081"
	DefaultDSPAddr      = "127.0.0.1:1234"
	DefaultTemplatePath = "/opt/camilla-control/templates/index.html"
	DefaultSourceMode   = "/var/lib/camilladsp/source-mode"
	DefaultSourceCtl    = "/usr/local/bin/sourcectl"
	DefaultMediaCtl     = "/usr/local/bin/mediactl"
	DefaultDeviceHelper = "/usr/local/lib/camilladsp/control-device.py"
	DefaultSudoPath     = "/usr/bin/sudo"
)

// Config holds runtime addresses and filesystem paths for the control panel server.
type Config struct {
	ListenAddr   string
	DSPAddr      string
	TemplatePath string
	SourceMode   string
	SourceCtl    string
	MediaCtl     string
	DeviceHelper string
	SudoPath     string
}

// Defaults returns the configuration matching the deployed Pi layout.
func Defaults() Config {
	return Config{
		ListenAddr:   envOr("PIPLAY_LISTEN", DefaultListenAddr),
		DSPAddr:      envOr("PIPLAY_DSP_ADDR", DefaultDSPAddr),
		TemplatePath: envOr("PIPLAY_TEMPLATE", DefaultTemplatePath),
		SourceMode:   envOr("PIPLAY_SOURCE_MODE", DefaultSourceMode),
		SourceCtl:    envOr("PIPLAY_SOURCECTL", DefaultSourceCtl),
		MediaCtl:     envOr("PIPLAY_MEDIACTL", DefaultMediaCtl),
		DeviceHelper: envOr("PIPLAY_DEVICE_HELPER", DefaultDeviceHelper),
		SudoPath:     envOr("PIPLAY_SUDO", DefaultSudoPath),
	}
}

// BindFlags registers CLI flags onto fs to override Config values.
func (c *Config) BindFlags(fs *flag.FlagSet) {
	fs.StringVar(&c.ListenAddr, "listen", c.ListenAddr, "HTTP listen address")
	fs.StringVar(&c.DSPAddr, "dsp", c.DSPAddr, "CamillaDSP WebSocket address")
	fs.StringVar(&c.TemplatePath, "template", c.TemplatePath, "path to control panel index.html")
	fs.StringVar(&c.SourceMode, "source-mode", c.SourceMode, "path to persisted source-mode file")
	fs.StringVar(&c.SourceCtl, "sourcectl", c.SourceCtl, "path to sourcectl helper")
	fs.StringVar(&c.MediaCtl, "mediactl", c.MediaCtl, "path to mediactl helper")
	fs.StringVar(&c.DeviceHelper, "device-helper", c.DeviceHelper, "path to control-device.py helper")
	fs.StringVar(&c.SudoPath, "sudo", c.SudoPath, "path to sudo binary")
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
