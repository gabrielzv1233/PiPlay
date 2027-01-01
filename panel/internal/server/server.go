package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gabrielzv1233/PiPlayer/panel/internal/dsp"
	"github.com/gabrielzv1233/PiPlayer/panel/internal/media"
	"github.com/gabrielzv1233/PiPlayer/panel/internal/source"
	"github.com/gabrielzv1233/PiPlayer/panel/internal/system"
)

var macPattern = regexp.MustCompile(`(?i)^[0-9a-f]{2}(:[0-9a-f]{2}){5}$`)

// Server exposes the production PiPlayer control panel HTTP routes.
type Server struct {
	TemplatePath string
	Source       *source.Manager
	DSP          *dsp.Client
	Media        *media.Cache
	System       *system.Monitor
	actionLock   sync.Mutex
}

func reply(w http.ResponseWriter, status int, data map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func success(w http.ResponseWriter, data map[string]any) {
	data["success"] = true
	data["error"] = ""
	if _, ok := data["output"]; !ok {
		data["output"] = ""
	}
	reply(w, 200, data)
}

func fail(w http.ResponseWriter, status int, msg string) {
	reply(w, status, map[string]any{"success": false, "error": msg, "output": ""})
}

// Handler returns the HTTP mux for /control/, /control/eq/, and /control/api/*.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/control/api/", s.api)
	mux.HandleFunc("/control/eq/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/control/eq/" {
			http.NotFound(w, r)
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" {
			w.WriteHeader(405)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><meta name="viewport" content="width=device-width,initial-scale=1"><title>Advanced EQ</title><body style="color-scheme:dark;background:#212124;color:#f5f5f7;font:16px system-ui;max-width:440px;margin:40px auto;padding:16px"><a style="color:#0a84ff" href="/control/">‹ Back</a><h2>Advanced EQ</h2><p style="color:#a0a0a8">CamCoreEQ will be available here once integrated.</p></body>`)
	})
	mux.HandleFunc("/control/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/control/" {
			http.NotFound(w, r)
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" {
			w.WriteHeader(405)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		http.ServeFile(w, r, s.TemplatePath)
	})
	return mux
}

func (s *Server) api(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		fail(w, 405, "Method not allowed")
		return
	}
	if r.Header.Get("X-Camilla-Control") != "1" {
		fail(w, 403, "Invalid request")
		return
	}
	a := strings.TrimPrefix(r.URL.Path, "/control/api/")
	if a == "levels" {
		success(w, map[string]any{"audio": s.DSP.Levels()})
		return
	}
	if a == "media" {
		success(w, s.Media.Response(s.Source.Mode(), time.Now()))
		return
	}
	if a == "status" {
		out, e := s.Source.Runner.Run(s.Source.SourceCtl, "status")
		if e != nil {
			fail(w, 500, e.Error())
			return
		}
		data := map[string]any{"output": out, "system": s.System.Info()}
		meta := s.Media.Response(s.Source.Mode(), time.Now())
		for k, v := range meta {
			data[k] = v
		}
		codec, _ := meta["codec"].(string)
		data["audio"] = s.DSP.AudioInfo(codec)
		success(w, data)
		return
	}
	s.actionLock.Lock()
	defer s.actionLock.Unlock()
	defer s.Media.RefreshSoon()
	switch a {
	case "connect-device", "disconnect-device", "forget-device", "device-info":
		var req struct {
			MAC string `json:"mac"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req) != nil || !macPattern.MatchString(req.MAC) {
			fail(w, 400, "Invalid device address")
			return
		}
		req.MAC = strings.ToUpper(req.MAC)
		helper := s.Source.DeviceHelper
		if a == "connect-device" {
			if _, e := s.Source.Runner.Run(helper, "device-info", req.MAC); e != nil {
				fail(w, 404, e.Error())
				return
			}
			if s.Source.Mode() != string(source.SourceBluetooth) {
				if _, e := s.Source.Runner.Run(s.Source.SourceCtl, "bluetooth"); e != nil {
					fail(w, 500, e.Error())
					return
				}
			}
		}
		out, e := s.Source.Runner.Run(helper, a, req.MAC)
		if e != nil {
			fail(w, 500, e.Error())
			return
		}
		if a == "device-info" {
			var d map[string]any
			if json.Unmarshal([]byte(out), &d) != nil {
				fail(w, 500, "Invalid device response")
				return
			}
			success(w, map[string]any{"devices": []any{d}})
			return
		}
		success(w, map[string]any{"output": out})
		return
	}
	path, args, ok := s.Source.CommandArgs(a)
	if !ok {
		fail(w, 400, "Unknown command")
		return
	}
	out, e := s.Source.Runner.Run(path, args...)
	if e != nil {
		fail(w, 500, e.Error())
		return
	}
	success(w, map[string]any{"output": out, "commandCompletedAt": time.Now().UnixMilli()})
}
