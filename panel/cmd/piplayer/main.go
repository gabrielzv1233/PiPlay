package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/gabrielzv1233/PiPlayer/panel/internal/config"
	"github.com/gabrielzv1233/PiPlayer/panel/internal/dsp"
	"github.com/gabrielzv1233/PiPlayer/panel/internal/media"
	"github.com/gabrielzv1233/PiPlayer/panel/internal/server"
	"github.com/gabrielzv1233/PiPlayer/panel/internal/source"
	"github.com/gabrielzv1233/PiPlayer/panel/internal/system"
)

func main() {
	cfg := config.Defaults()
	cfg.BindFlags(flag.CommandLine)
	flag.Parse()

	src := &source.Manager{
		ModeFile:     cfg.SourceMode,
		SourceCtl:    cfg.SourceCtl,
		MediaCtl:     cfg.MediaCtl,
		DeviceHelper: cfg.DeviceHelper,
		Runner:       source.NewSudoRunner(cfg.SudoPath),
	}
	cache := media.NewCache()
	go cache.SampleLoop(src)

	srv := &server.Server{
		TemplatePath: cfg.TemplatePath,
		Source:       src,
		DSP:          dsp.NewClient(cfg.DSPAddr),
		Media:        cache,
		System:       &system.Monitor{},
	}

	log.Printf("Live Camilla control listening on %s", cfg.ListenAddr)
	log.Fatal((&http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      85 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16384,
	}).ListenAndServe())
}
