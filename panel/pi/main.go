package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

var commands = map[string][]string{
	"airplay": {"sourcectl", "airplay"}, "bluetooth": {"sourcectl", "bluetooth"}, "toggle": {"sourcectl", "toggle"}, "pair": {"sourcectl", "pair"}, "cancel-pair": {"sourcectl", "cancel-pair"}, "reconnect": {"sourcectl", "reconnect"}, "reset": {"sourcectl", "reset"}, "status": {"sourcectl", "status"}, "play": {"mediactl", "play"}, "pause": {"mediactl", "pause"}, "play-pause": {"mediactl", "toggle"}, "next": {"mediactl", "next"}, "previous": {"mediactl", "previous"},
}
var macPattern = regexp.MustCompile(`(?i)^[0-9a-f]{2}(:[0-9a-f]{2}){5}$`)
var actionLock sync.Mutex
var cpuLock sync.Mutex
var lastTotal, lastIdle uint64

func run(path string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/sudo", append([]string{"-n", path}, args...)...)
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
func systemInfo() map[string]any {
	m := map[string]any{}
	if b, e := os.ReadFile("/proc/meminfo"); e == nil {
		v := map[string]int64{}
		for _, line := range strings.Split(string(b), "\n") {
			f := strings.Fields(line)
			if len(f) >= 2 {
				n, _ := strconv.ParseInt(f[1], 10, 64)
				v[strings.TrimSuffix(f[0], ":")] = n
			}
		}
		if v["MemTotal"] > 0 && v["MemAvailable"] > 0 {
			m["memoryTotal"] = v["MemTotal"] / 1024
			m["memoryUsed"] = (v["MemTotal"] - v["MemAvailable"]) / 1024
		}
	}
	if b, e := os.ReadFile("/sys/class/thermal/thermal_zone0/temp"); e == nil {
		if n, e := strconv.ParseFloat(strings.TrimSpace(string(b)), 64); e == nil {
			m["temperature"] = n / 1000
		}
	}
	if b, e := os.ReadFile("/proc/uptime"); e == nil {
		f := strings.Fields(string(b))
		if len(f) > 0 {
			if n, e := strconv.ParseFloat(f[0], 64); e == nil {
				m["uptime"] = int64(n)
			}
		}
	}
	cpuLock.Lock()
	defer cpuLock.Unlock()
	if b, e := os.ReadFile("/proc/stat"); e == nil {
		f := strings.Fields(strings.SplitN(string(b), "\n", 2)[0])
		if len(f) >= 9 {
			var total, idle uint64
			for i := 1; i <= 8; i++ {
				n, _ := strconv.ParseUint(f[i], 10, 64)
				total += n
				if i == 4 || i == 5 {
					idle += n
				}
			}
			if lastTotal > 0 && total > lastTotal && idle >= lastIdle && idle-lastIdle <= total-lastTotal {
				m["cpu"] = 100 * float64((total-lastTotal)-(idle-lastIdle)) / float64(total-lastTotal)
			}
			lastTotal, lastIdle = total, idle
		}
	}
	return m
}
func api(w http.ResponseWriter, r *http.Request) {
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
		success(w, map[string]any{"audio": levels()})
		return
	}
	if a == "media" {
		success(w, media.response(sourceMode(), time.Now()))
		return
	}
	if a == "status" {
		out, e := run("/usr/local/bin/sourcectl", "status")
		if e != nil {
			fail(w, 500, e.Error())
			return
		}
		data := map[string]any{"output": out, "system": systemInfo()}
		meta := media.response(sourceMode(), time.Now())
		for k, v := range meta {
			data[k] = v
		}
		codec, _ := meta["codec"].(string)
		data["audio"] = audioInfo(codec)
		success(w, data)
		return
	}
	actionLock.Lock()
	defer actionLock.Unlock()
	defer refreshMediaSoon()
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
		helper := "/usr/local/lib/camilladsp/control-device.py"
		if a == "connect-device" {
			if _, e := run(helper, "device-info", req.MAC); e != nil {
				fail(w, 404, e.Error())
				return
			}
			if b, e := os.ReadFile("/var/lib/camilladsp/source-mode"); e != nil || strings.TrimSpace(string(b)) != "bluetooth" {
				if _, e := run("/usr/local/bin/sourcectl", "bluetooth"); e != nil {
					fail(w, 500, e.Error())
					return
				}
			}
		}
		out, e := run(helper, a, req.MAC)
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
	args, ok := commands[a]
	if !ok {
		fail(w, 400, "Unknown command")
		return
	}
	out, e := run("/usr/local/bin/"+args[0], args[1:]...)
	if e != nil {
		fail(w, 500, e.Error())
		return
	}
	success(w, map[string]any{"output": out, "commandCompletedAt": time.Now().UnixMilli()})
}
func main() {
	go sampleMedia()
	mux := http.NewServeMux()
	mux.HandleFunc("/control/api/", api)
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
		http.ServeFile(w, r, "/opt/camilla-control/templates/index.html")
	})
	log.Println("Live Camilla control listening on 127.0.0.1:8081")
	log.Fatal((&http.Server{Addr: "127.0.0.1:8081", Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 85 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16384}).ListenAndServe())
}
