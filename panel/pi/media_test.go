package main

import (
	"math"
	"testing"
	"time"
)

func TestPlaybackCache(t *testing.T) {
	c := &mediaCache{}
	now := time.Now()
	tr := map[string]any{"title": "Track A", "artist": "Artist", "duration": 192.0}
	sample := map[string]any{"mode": "airplay", "receiver": ":1.1", "sender": "sender-a", "playing": true, "track": tr, "progressToken": "a", "progressPosition": 57.2, "progressDuration": 192.3}
	c.update(sample, now)
	pos := func(at time.Time) float64 {
		v, _ := numberValue(c.response("airplay", at)["track"].(map[string]any), "position")
		return v
	}
	assert := func(got, want float64) {
		if math.Abs(got-want) > .01 {
			t.Fatalf("position %.3f != %.3f", got, want)
		}
	}
	assert(pos(now), 57.2)
	c.update(sample, now.Add(5*time.Second))
	assert(pos(now.Add(5*time.Second)), 62.2)
	c.update(map[string]any{"mode": "airplay", "receiver": ":1.1", "playing": false}, now.Add(6*time.Second))
	assert(pos(now.Add(40*time.Second)), 63.2)
	if c.response("airplay", now.Add(7*time.Second))["track"].(map[string]any)["title"] != "Track A" {
		t.Fatal("lost paused metadata")
	}
	sample["progressToken"] = "b"
	sample["progressPosition"] = 70.0
	c.update(sample, now.Add(41*time.Second))
	assert(pos(now.Add(42*time.Second)), 71)
	sample["track"] = map[string]any{"title": "Track B", "duration": 192.0}
	c.update(sample, now.Add(43*time.Second))
	if _, ok := c.response("airplay", now.Add(43*time.Second))["track"].(map[string]any)["position"]; ok {
		t.Fatal("reused previous track position")
	}
	if c.response("bluetooth", now)["track"] != nil {
		t.Fatal("leaked across modes")
	}
	c.update(map[string]any{"mode": "airplay", "receiver": ":1.2", "playing": false}, now.Add(44*time.Second))
	if c.response("airplay", now.Add(44*time.Second))["track"] != nil {
		t.Fatal("leaked across receiver restart")
	}
}
func TestBluetoothMissingPlayer(t *testing.T) {
	c := &mediaCache{}
	now := time.Now()
	s := map[string]any{"mode": "bluetooth", "receiverConnected": true, "sender": "phone-a", "playing": true, "track": map[string]any{"title": "Track", "duration": 120.0, "position": 12.0}}
	c.update(s, now)
	c.update(map[string]any{"mode": "bluetooth", "receiverConnected": true, "sender": "phone-a"}, now.Add(time.Second))
	m := c.response("bluetooth", now.Add(2*time.Second))
	if m["track"] == nil || m["playbackKnown"] != false {
		t.Fatal("missing player erased cached song or invented status")
	}
	if p, _ := numberValue(m["track"].(map[string]any), "position"); p != 13 {
		t.Fatalf("expected frozen position 13, got %v", p)
	}
	c.update(map[string]any{"mode": "bluetooth", "receiverConnected": false}, now.Add(3*time.Second))
	if c.response("bluetooth", now.Add(3*time.Second))["track"] != nil {
		t.Fatal("disconnected track retained")
	}
	c.update(s, now.Add(4*time.Second))
	c.update(map[string]any{"mode": "bluetooth", "receiverConnected": true, "sender": "phone-b"}, now.Add(5*time.Second))
	if c.response("bluetooth", now.Add(5*time.Second))["track"] != nil {
		t.Fatal("leaked across phones")
	}
}
