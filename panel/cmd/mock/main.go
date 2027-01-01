package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gabrielzv1233/PiPlayer/panel/web"
)

type Device struct {
	MAC       string `json:"mac"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Trusted   bool   `json:"trusted"`
	Profile   string `json:"profile"`
	Codec     string `json:"codec"`
	Connected bool   `json:"connected"`
}
type TrackInfo struct {
	Title    string `json:"title"`
	Artist   string `json:"artist"`
	Album    string `json:"album"`
	Duration int    `json:"duration"`
	Position int    `json:"position"`
}
type AudioInfo struct {
	BitDepth   int     `json:"bitDepth"`
	PCMBitrate int     `json:"pcmBitrate"`
	Codec      string  `json:"codec,omitempty"`
	SampleRate int     `json:"sampleRate"`
	Channels   int     `json:"channels"`
	Format     string  `json:"format"`
	Config     string  `json:"config"`
	Load       float64 `json:"load"`
	Clips      int     `json:"clips"`
	Left       float64 `json:"left"`
	Right      float64 `json:"right"`
}
type SystemInfo struct {
	CPU         float64 `json:"cpu"`
	Temperature float64 `json:"temperature"`
	MemoryUsed  int     `json:"memoryUsed"`
	MemoryTotal int     `json:"memoryTotal"`
	Uptime      int     `json:"uptime"`
}

var started = time.Now()
var tracks = []TrackInfo{
	{Title: "ROCKSTAR GIRL", Artist: "Juice WRLD", Album: "ROCKSTAR GIRL - Single", Duration: 142},
	{Title: "Stay High", Artist: "Juice WRLD", Album: "Legends Never Die", Duration: 168},
	{Title: "Blood On My Jeans", Artist: "Juice WRLD", Album: "Legends Never Die", Duration: 154},
}

type Response struct {
	Mode     string      `json:"mode,omitempty"`
	Codec    string      `json:"codec,omitempty"`
	Protocol string      `json:"protocol,omitempty"`
	Preview  bool        `json:"preview,omitempty"`
	Track    *TrackInfo  `json:"track,omitempty"`
	Audio    *AudioInfo  `json:"audio,omitempty"`
	System   *SystemInfo `json:"system,omitempty"`
	Success  bool        `json:"success"`
	Output   string      `json:"output"`
	Error    string      `json:"error"`
	Devices  []Device    `json:"devices,omitempty"`
	Playing  *bool       `json:"playing,omitempty"`
}
type State struct {
	sync.Mutex
	Mode       string
	Devices    []Device
	Playing    bool
	Track      int
	Position   float64
	Updated    time.Time
	PairUntil  time.Time
	Generation int
	NextDevice int
}

var state = State{Mode: "airplay", Track: 1, Position: 38, Updated: time.Now(), NextDevice: 3, Devices: []Device{
	{MAC: "02:00:00:00:00:01", Name: "iPhone", Type: "phone", Trusted: true, Profile: "A2DP", Codec: "SBC"},
	{MAC: "02:00:00:00:00:02", Name: "Laptop", Type: "computer", Trusted: true, Profile: "A2DP", Codec: "SBC"},
}}

func active(v bool) string {
	if v {
		return "active"
	}
	return "inactive"
}
func yes(v bool) string {
	if v {
		return "yes"
	}
	return "no"
}
func (s *State) pairing() bool { return time.Now().Before(s.PairUntil) }
func (s *State) stopPair()     { s.Generation++; s.PairUntil = time.Time{} }
func (s *State) disconnectAll() {
	for i := range s.Devices {
		s.Devices[i].Connected = false
	}
	s.Playing = false
}
func (s *State) connect(i int) { s.disconnectAll(); s.Devices[i].Connected = true }
func (s *State) startPair() {
	s.stopPair()
	s.PairUntil = time.Now().Add(60 * time.Second)
	id := s.Generation
	go func() {
		time.Sleep(15 * time.Second)
		s.Lock()
		defer s.Unlock()
		if s.Generation != id || !s.pairing() || s.Mode != "bluetooth" {
			return
		}
		s.Devices = append(s.Devices, Device{MAC: fmt.Sprintf("02:00:00:00:00:%02X", s.NextDevice), Name: fmt.Sprintf("New phone %d", s.NextDevice-2), Type: "phone", Trusted: true, Profile: "A2DP", Codec: "SBC"})
		s.NextDevice++
		s.connect(len(s.Devices) - 1)
		s.stopPair()
	}()
}
func (s *State) switchMode(mode string) {
	if s.Mode == mode {
		return
	}
	s.stopPair()
	s.disconnectAll()
	s.Mode = mode
	if mode == "bluetooth" {
		if len(s.Devices) > 0 {
			s.connect(0)
		} else {
			s.startPair()
		}
	}
}
func (s *State) status() string {
	bt := s.Mode == "bluetooth"
	p := s.pairing()
	out := fmt.Sprintf("Saved mode: %s\n\nshairport-sync         %s\nbluealsa               %s\nbluealsa-aplay         %s\ncamilladsp             active\ncamilla-bt-pair        %s\n\n        Powered: %s\n        Discoverable: %s\n        Pairable: %s\n\nPaired devices:\n", s.Mode, active(!bt), active(bt), active(bt), active(p), yes(bt), yes(p), yes(p))
	for _, d := range s.Devices {
		out += fmt.Sprintf("Device %s %s\n", d.MAC, d.Name)
	}
	out += "\nConnected devices:\n"
	for _, d := range s.Devices {
		if d.Connected {
			out += fmt.Sprintf("Device %s %s\n", d.MAC, d.Name)
		}
	}
	return strings.TrimSpace(out)
}
func (s *State) levels(now time.Time) (float64, float64) {
	if !s.Playing {
		return -72, -72
	}
	t := float64(now.UnixMilli()%100000) / 1000
	return -17 + 7*math.Sin(t*8) + 5*math.Sin(t*17), -18 + 6*math.Sin(t*8+.7) + 5*math.Sin(t*15)
}
func reply(w http.ResponseWriter, code int, r Response) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(r)
}
func api(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		reply(w, 405, Response{Error: "Method not allowed"})
		return
	}
	if r.Header.Get("X-Camilla-Control") != "1" {
		reply(w, 403, Response{Error: "Invalid request"})
		return
	}
	a := strings.TrimPrefix(r.URL.Path, "/control/api/")
	s := &state
	s.Lock()
	defer s.Unlock()
	out := ""
	now := time.Now()
	if s.Playing {
		s.Position += now.Sub(s.Updated).Seconds()
	}
	s.Updated = now
	if s.Position >= float64(tracks[(s.Track-1)%len(tracks)].Duration) {
		s.Track++
		s.Position = 0
	}
	switch a {
	case "levels":
		l, r := s.levels(now)
		reply(w, 200, Response{Success: true, Audio: &AudioInfo{Left: l, Right: r}})
		return
	case "status", "media":
		p := s.Playing
		track := tracks[(s.Track-1)%len(tracks)]
		track.Position = int(s.Position)
		var trackPtr *TrackInfo = &track
		if s.Mode == "bluetooth" {
			connected := false
			for _, d := range s.Devices {
				connected = connected || d.Connected
			}
			if !connected {
				trackPtr = nil
			}
		}
		left, right := s.levels(now)
		codec := "ALAC"
		if s.Mode == "bluetooth" {
			codec = ""
			for _, d := range s.Devices {
				if d.Connected {
					codec = d.Codec
					break
				}
			}
		}
		audio := AudioInfo{SampleRate: 44100, Channels: 2, Format: "S16_LE", BitDepth: 16, PCMBitrate: 44100 * 16 * 2, Codec: codec, Config: "Default", Load: 0.4, Clips: 0, Left: left, Right: right}
		sys := SystemInfo{CPU: 3.0 + 1.8*math.Sin(float64(now.Unix())/5), Temperature: 48.5, MemoryUsed: 209, MemoryTotal: 904, Uptime: int(time.Since(started).Seconds())}
		protocol := "AirPlay 1"
		if s.Mode == "bluetooth" {
			protocol = "Bluetooth A2DP"
		}
		if a == "media" {
			reply(w, 200, Response{Preview: true, Success: true, Mode: s.Mode, Codec: codec, Protocol: protocol, Playing: &p, Track: trackPtr})
			return
		}
		reply(w, 200, Response{Preview: true, Success: true, Mode: s.Mode, Codec: codec, Protocol: protocol, Output: s.status(), Devices: s.Devices, Playing: &p, Track: trackPtr, Audio: &audio, System: &sys})
		return
	case "airplay", "bluetooth":
		s.switchMode(a)
		out = "Switched to " + a
	case "toggle":
		if s.Mode == "airplay" {
			s.switchMode("bluetooth")
		} else {
			s.switchMode("airplay")
		}
		out = "Switched to " + s.Mode
	case "pair":
		s.switchMode("bluetooth")
		s.startPair()
		out = "Pairing open for 60 seconds"
	case "cancel-pair":
		s.stopPair()
		out = "Pairing cancelled"
	case "reconnect":
		if s.Mode != "bluetooth" {
			reply(w, 409, Response{Error: "Bluetooth mode is not active"})
			return
		}
		if len(s.Devices) > 0 {
			s.connect(0)
		}
		out = "Reconnect requested"
	case "reset":
		s.stopPair()
		s.disconnectAll()
		s.Devices = nil
		if s.Mode == "bluetooth" {
			s.startPair()
		}
		out = "Pairings cleared"
	case "connect-device", "disconnect-device", "forget-device", "device-info":
		var req struct {
			MAC string `json:"mac"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
			reply(w, 400, Response{Error: "Invalid device request"})
			return
		}
		i := -1
		for j, d := range s.Devices {
			if strings.EqualFold(d.MAC, req.MAC) {
				i = j
				break
			}
		}
		if i < 0 {
			reply(w, 404, Response{Error: "Device not found"})
			return
		}
		switch a {
		case "connect-device":
			s.switchMode("bluetooth")
			s.stopPair()
			s.connect(i)
			out = "Connected"
		case "disconnect-device":
			if s.Devices[i].Connected {
				s.Devices[i].Connected = false
				s.Playing = false
			}
			out = "Disconnected"
		case "forget-device":
			if s.Devices[i].Connected {
				s.Playing = false
			}
			s.Devices = append(s.Devices[:i], s.Devices[i+1:]...)
			out = "Device forgotten"
		case "device-info":
			reply(w, 200, Response{Success: true, Devices: []Device{s.Devices[i]}})
			return
		}
	case "play", "pause", "play-pause", "next", "previous":
		if s.Mode == "bluetooth" {
			connected := false
			for _, d := range s.Devices {
				connected = connected || d.Connected
			}
			if !connected {
				reply(w, 409, Response{Error: "No connected Bluetooth media player"})
				return
			}
		}
		switch a {
		case "play":
			s.Playing = true
		case "pause":
			s.Playing = false
		case "play-pause":
			s.Playing = !s.Playing
		case "next":
			s.Track++
			s.Position = 0
		case "previous":
			s.Position = 0
			if s.Track > 1 {
				s.Track--
			}
		}
		out = fmt.Sprintf("Simulated %s: track %d, playing=%t", a, s.Track, s.Playing)
	default:
		reply(w, 400, Response{Error: "Unknown command"})
		return
	}
	log.Printf("%s: %s", a, out)
	reply(w, 200, Response{Success: true, Output: out})
}
func main() {
	addr := flag.String("listen", "127.0.0.1:8081", "mock HTTP listen address")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("/control/api/", api)
	mux.HandleFunc("/control/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/control/" {
			http.NotFound(w, r)
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" {
			w.WriteHeader(405)
			return
		}
		data, err := os.ReadFile("web/index.html")
		if err != nil {
			data = web.IndexHTML
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(data)
	})
	mux.HandleFunc("/control/eq/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/control/eq/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><meta name="viewport" content="width=device-width,initial-scale=1"><title>Advanced EQ</title><body style="color-scheme:dark;background:#212124;color:#f5f5f7;font:16px system-ui;max-width:440px;margin:40px auto;padding:16px"><a style="color:#0a84ff" href="/control/">‹ Back</a><h2>Advanced EQ</h2><p style="color:#a0a0a8">CamCoreEQ will be available here once integrated.</p></body>`)
	})
	mux.HandleFunc("/gui/index.html", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<!doctype html><meta name="viewport" content="width=device-width"><title>DSP preview</title><body style="background:#000;color:#fff;font:16px system-ui;padding:30px"><p>CamillaGUI is not part of this preview.</p><a style="color:#0a84ff" href="/control/">Back</a></body>`)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, "/control/", 302)
	})
	log.Printf("Mock control panel: http://%s (Ctrl+C to stop)", *addr)
	log.Fatal((&http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second}).ListenAndServe())
}
