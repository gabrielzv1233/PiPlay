package dsp

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// Client talks to a running CamillaDSP instance over its control WebSocket.
type Client struct {
	sync.Mutex
	addr   string
	conn   net.Conn
	reader *bufio.Reader
}

// NewClient creates a lazy WebSocket client for addr (e.g. "127.0.0.1:1234").
func NewClient(addr string) *Client {
	if addr == "" {
		addr = "127.0.0.1:1234"
	}
	return &Client{addr: addr}
}

func (d *Client) close() {
	if d.conn != nil {
		d.conn.Close()
		d.conn = nil
		d.reader = nil
	}
}

func (d *Client) open() error {
	c, err := net.DialTimeout("tcp", d.addr, time.Second)
	if err != nil {
		return err
	}
	d.conn = c
	d.reader = bufio.NewReader(c)
	c.SetDeadline(time.Now().Add(2 * time.Second))
	keyBytes := make([]byte, 16)
	if _, err = rand.Read(keyBytes); err != nil {
		return err
	}
	key := base64.StdEncoding.EncodeToString(keyBytes)
	_, err = fmt.Fprintf(c, "GET / HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n", d.addr, key)
	if err != nil {
		return err
	}
	res, err := http.ReadResponse(d.reader, nil)
	if err != nil {
		return err
	}
	sum := sha1.Sum([]byte(key + wsGUID))
	if res.StatusCode != 101 || !strings.EqualFold(res.Header.Get("Upgrade"), "websocket") || res.Header.Get("Sec-WebSocket-Accept") != base64.StdEncoding.EncodeToString(sum[:]) {
		return errors.New("DSP WebSocket handshake rejected")
	}
	return nil
}

func (d *Client) send(op byte, p []byte) error {
	if len(p) > 125 {
		return errors.New("unexpected long telemetry request")
	}
	mask := make([]byte, 4)
	if _, e := rand.Read(mask); e != nil {
		return e
	}
	frame := []byte{0x80 | op, 0x80 | byte(len(p))}
	frame = append(frame, mask...)
	for i, b := range p {
		frame = append(frame, b^mask[i%4])
	}
	n, e := d.conn.Write(frame)
	if e == nil && n != len(frame) {
		return io.ErrShortWrite
	}
	return e
}

func (d *Client) receive() ([]byte, error) {
	var out []byte
	started := false
	for {
		var h [2]byte
		if _, e := io.ReadFull(d.reader, h[:]); e != nil {
			return nil, e
		}
		fin := h[0]&0x80 != 0
		op := h[0] & 15
		if h[0]&0x70 != 0 || h[1]&0x80 != 0 {
			return nil, errors.New("invalid DSP frame")
		}
		n := uint64(h[1] & 127)
		if n == 126 {
			var x uint16
			if e := binary.Read(d.reader, binary.BigEndian, &x); e != nil {
				return nil, e
			}
			n = uint64(x)
		} else if n == 127 {
			if e := binary.Read(d.reader, binary.BigEndian, &n); e != nil {
				return nil, e
			}
		}
		if n > 4<<20 || uint64(len(out))+n > 4<<20 {
			return nil, errors.New("DSP frame too large")
		}
		p := make([]byte, int(n))
		if _, e := io.ReadFull(d.reader, p); e != nil {
			return nil, e
		}
		switch op {
		case 8:
			return nil, io.EOF
		case 9:
			if !fin || n > 125 {
				return nil, errors.New("bad ping")
			}
			if e := d.send(10, p); e != nil {
				return nil, e
			}
			continue
		case 10:
			continue
		case 1:
			if started {
				return nil, errors.New("unexpected text frame")
			}
			started = true
		case 0:
			if !started {
				return nil, errors.New("unexpected continuation")
			}
		default:
			return nil, errors.New("unsupported frame")
		}
		out = append(out, p...)
		if fin {
			return out, nil
		}
	}
}

// Query executes a single CamillaDSP WebSocket command and returns its Ok value.
func (d *Client) Query(name string, request any) (json.RawMessage, error) {
	d.Lock()
	defer d.Unlock()
	if d.conn == nil {
		if e := d.open(); e != nil {
			d.close()
			return nil, e
		}
	}
	d.conn.SetDeadline(time.Now().Add(2 * time.Second))
	p, e := json.Marshal(request)
	if e != nil {
		return nil, e
	}
	if e = d.send(1, p); e != nil {
		d.close()
		return nil, e
	}
	raw, e := d.receive()
	if e != nil {
		d.close()
		return nil, e
	}
	var reply map[string]struct {
		Result json.RawMessage `json:"result"`
		Value  json.RawMessage `json:"value"`
	}
	if e = json.Unmarshal(raw, &reply); e != nil {
		d.close()
		return nil, e
	}
	r, ok := reply[name]
	if !ok || string(r.Result) != `"Ok"` {
		return nil, errors.New("DSP command unavailable: " + name)
	}
	return r.Value, nil
}

func (d *Client) value(name string, dest any) bool {
	v, e := d.Query(name, name)
	return e == nil && len(v) > 0 && string(v) != "null" && json.Unmarshal(v, dest) == nil
}

// Levels returns recent stereo playback signal peak levels in dBFS.
func (d *Client) Levels() map[string]any {
	a := map[string]any{}
	v, e := d.Query("GetPlaybackSignalPeakSince", map[string]float64{"GetPlaybackSignalPeakSince": 0.2})
	var peaks []float64
	if e == nil && json.Unmarshal(v, &peaks) == nil && len(peaks) >= 2 {
		a["left"] = peaks[0]
		a["right"] = peaks[1]
	}
	return a
}

// AudioInfo returns active stream format, config name, processing load, and clip count.
func (d *Client) AudioInfo(codec string) map[string]any {
	a := map[string]any{}
	if codec != "" {
		a["codec"] = codec
	}
	var raw string
	if d.value("GetConfigJson", &raw) {
		var c struct {
			Title   string `json:"title"`
			Devices struct {
				Samplerate int `json:"samplerate"`
				Playback   struct {
					Channels int    `json:"channels"`
					Format   string `json:"format"`
				} `json:"playback"`
			} `json:"devices"`
		}
		if json.Unmarshal([]byte(raw), &c) == nil {
			a["sampleRate"] = c.Devices.Samplerate
			a["channels"] = c.Devices.Playback.Channels
			a["format"] = c.Devices.Playback.Format
			a["config"] = c.Title
			if c.Title == "" {
				var path string
				if d.value("GetConfigFilePath", &path) {
					parts := strings.Split(path, "/")
					a["config"] = parts[len(parts)-1]
				}
			}
			bits := map[string]int{"S16_LE": 16, "S24_3_LE": 24, "S24_4_LJ": 24, "S24_4_RJ": 24, "S32_LE": 32, "F32_LE": 32, "F64_LE": 64}[c.Devices.Playback.Format]
			if bits > 0 && c.Devices.Samplerate > 0 && c.Devices.Playback.Channels > 0 {
				a["bitDepth"] = bits
				a["pcmBitrate"] = c.Devices.Samplerate * c.Devices.Playback.Channels * bits
			}
		}
	}
	var load float64
	if d.value("GetProcessingLoad", &load) {
		a["load"] = load
	}
	var clips int64
	if d.value("GetClippedSamples", &clips) {
		a["clips"] = clips
	}
	return a
}
