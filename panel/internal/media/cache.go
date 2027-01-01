package media

import (
	"encoding/json"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/gabrielzv1233/PiPlayer/panel/internal/source"
)

// Cache holds the latest sampled playback metadata and position anchor.
// A single background sampler updates it so browsers never spawn per-client D-Bus calls.
type Cache struct {
	sync.Mutex
	data                                                         map[string]any
	track                                                        map[string]any
	mode, sender, receiver, playerDevice, trackID, progressToken string
	position, lastBTPosition                                     float64
	hasPosition, advancing, hasBTPosition                        bool
	anchor                                                       time.Time
	observed                                                     time.Time
	wake                                                         chan struct{}
}

// NewCache creates an empty media cache with a buffered sampler wake channel.
func NewCache() *Cache {
	return &Cache{wake: make(chan struct{}, 1)}
}

func textValue(m map[string]any, k string) string { v, _ := m[k].(string); return v }

func numberValue(m map[string]any, k string) (float64, bool) {
	v, ok := m[k].(float64)
	return v, ok && !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0
}

func copyMap(m map[string]any) map[string]any {
	n := make(map[string]any, len(m))
	for k, v := range m {
		n[k] = v
	}
	return n
}

func (c *Cache) resetTrack() {
	c.track = nil
	c.trackID = ""
	c.hasPosition = false
	c.hasBTPosition = false
	c.advancing = false
	c.position = 0
}

func (c *Cache) at(now time.Time) float64 {
	n := c.position
	if c.advancing && !c.anchor.IsZero() {
		n += math.Max(0, now.Sub(c.anchor).Seconds())
	}
	if d, ok := numberValue(c.track, "duration"); ok && d > 0 {
		n = math.Min(d, n)
	}
	return n
}

// Update merges a newly sampled helper snapshot into the cache.
func (c *Cache) Update(m map[string]any, now time.Time) {
	c.Lock()
	defer c.Unlock()
	mode := textValue(m, "mode")
	if mode != c.mode {
		c.resetTrack()
		c.mode = mode
		c.sender = ""
		c.receiver = ""
		c.playerDevice = ""
		c.progressToken = ""
		c.data = nil
	}
	disconnected, reported := m["receiverConnected"].(bool)
	disconnected = reported && !disconnected
	sender, receiver, player := textValue(m, "sender"), textValue(m, "receiver"), textValue(m, "playerDevice")
	changed := sender != "" && c.sender != "" && sender != c.sender || receiver != "" && c.receiver != "" && receiver != c.receiver || player != "" && c.playerDevice != "" && player != c.playerDevice
	if disconnected || changed {
		c.resetTrack()
		c.data = nil
	}
	if sender != "" {
		c.sender = sender
	}
	if receiver != "" {
		c.receiver = receiver
	}
	if player != "" {
		c.playerDevice = player
	}
	if disconnected {
		c.sender = ""
		c.receiver = ""
		c.playerDevice = ""
		c.progressToken = ""
	}
	prev := c.data
	c.data = copyMap(m)
	for _, k := range []string{"track", "trackId", "progressToken", "progressPosition", "progressDuration", "sender", "receiver", "playerDevice"} {
		delete(c.data, k)
	}
	playing, known := m["playing"].(bool)
	if disconnected {
		playing = false
		known = true
		c.data["playing"] = false
	}
	if !known {
		if old, ok := prev["playing"].(bool); ok {
			c.data["playing"] = old
		}
	}
	c.data["playbackKnown"] = known
	c.data["trackCached"] = false
	c.observed = now
	if disconnected {
		return
	}
	at := now
	if !c.observed.IsZero() && c.anchor.Before(now.Add(-10*time.Second)) {
		at = c.anchor.Add(4 * time.Second)
	}
	oldPos := c.at(at)
	newTrack, hasTrack := m["track"].(map[string]any)
	hasTrack = hasTrack && textValue(newTrack, "title") != ""
	id := textValue(m, "trackId")
	if hasTrack {
		isNew := c.track == nil || (id != "" && c.trackID != "" && id != c.trackID) || textValue(c.track, "title") != textValue(newTrack, "title") || (textValue(newTrack, "artist") != "" && textValue(c.track, "artist") != "" && textValue(c.track, "artist") != textValue(newTrack, "artist")) || (textValue(newTrack, "album") != "" && textValue(c.track, "album") != "" && textValue(c.track, "album") != textValue(newTrack, "album"))
		if isNew {
			c.resetTrack()
			oldPos = 0
			c.track = map[string]any{}
		}
		for k, v := range newTrack {
			if k != "position" {
				if str, ok := v.(string); !ok || str != "" {
					c.track[k] = v
				}
			}
		}
		if id != "" {
			c.trackID = id
		}
		if p, ok := numberValue(newTrack, "position"); ok && mode == "bluetooth" {
			if !c.hasBTPosition || p != c.lastBTPosition {
				oldPos = p
			}
			c.lastBTPosition = p
			c.hasBTPosition = true
			c.hasPosition = true
		}
	} else if c.track != nil {
		c.data["trackCached"] = true
	}
	if mode == "airplay" {
		token := textValue(m, "progressToken")
		if token != "" && token != c.progressToken && c.track != nil {
			c.progressToken = token
			if p, ok := numberValue(m, "progressPosition"); ok && c.track != nil {
				duration, valid := numberValue(m, "progressDuration")
				knownDuration, hasDuration := numberValue(c.track, "duration")
				// Don't associate a stale progress packet with a different-duration track.
				if valid && (!hasDuration || math.Abs(duration-knownDuration) < 5) {
					oldPos = p
					c.hasPosition = true
					if !hasDuration {
						c.track["duration"] = duration
					}
				}
			}
		}
	}
	c.position = oldPos
	c.anchor = now
	c.advancing = known && playing && c.hasPosition
}

// Response returns a copy of the cached metadata for mode at timestamp now.
func (c *Cache) Response(mode string, now time.Time) map[string]any {
	c.Lock()
	defer c.Unlock()
	if mode != c.mode || c.data == nil {
		return map[string]any{"mode": mode, "playbackKnown": false}
	}
	m := copyMap(c.data)
	fresh := now.Sub(c.observed) < 4*time.Second
	if !fresh {
		m["playbackKnown"] = false
	}
	if c.track != nil {
		t := copyMap(c.track)
		if c.hasPosition {
			at := now
			if !fresh {
				at = c.observed.Add(4 * time.Second)
			}
			t["position"] = c.at(at)
		}
		m["track"] = t
	}
	return m
}

// SampleLoop polls the configured device helper every second (or earlier when woken).
func (c *Cache) SampleLoop(src *source.Manager) {
	if c.wake == nil {
		c.wake = make(chan struct{}, 1)
	}
	for {
		started := time.Now()
		raw, e := src.Runner.Run(src.DeviceHelper, "snapshot")
		var m map[string]any
		if e == nil && json.Unmarshal([]byte(raw), &m) == nil && m != nil && strings.TrimSpace(textValue(m, "mode")) == src.Mode() {
			m["sampledAt"] = started.UnixMilli()
			c.Update(m, time.Now())
		}
		select {
		case <-c.wake:
		case <-time.After(time.Second):
		}
	}
}

// RefreshSoon triggers an immediate background metadata poll without blocking.
func (c *Cache) RefreshSoon() {
	if c.wake == nil {
		return
	}
	select {
	case c.wake <- struct{}{}:
	default:
	}
}
