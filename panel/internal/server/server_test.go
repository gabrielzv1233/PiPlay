package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gabrielzv1233/PiPlayer/panel/internal/dsp"
	"github.com/gabrielzv1233/PiPlayer/panel/internal/media"
	"github.com/gabrielzv1233/PiPlayer/panel/internal/source"
	"github.com/gabrielzv1233/PiPlayer/panel/internal/system"
)

type fakeRunner struct {
	calls []string
	fn    func(path string, args ...string) (string, error)
}

func (f *fakeRunner) Run(path string, args ...string) (string, error) {
	f.calls = append(f.calls, path+" "+strings.Join(args, " "))
	if f.fn != nil {
		return f.fn(path, args...)
	}
	return "ok", nil
}

func newTestServer(t *testing.T, mode string, r source.Runner) *Server {
	t.Helper()
	dir := t.TempDir()
	modeFile := filepath.Join(dir, "source-mode")
	if err := os.WriteFile(modeFile, []byte(mode+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	tpl := filepath.Join(dir, "index.html")
	if err := os.WriteFile(tpl, []byte("<!doctype html><title>test</title>"), 0644); err != nil {
		t.Fatal(err)
	}
	return &Server{
		TemplatePath: tpl,
		Source: &source.Manager{
			ModeFile:     modeFile,
			SourceCtl:    "/usr/local/bin/sourcectl",
			MediaCtl:     "/usr/local/bin/mediactl",
			DeviceHelper: "/usr/local/lib/camilladsp/control-device.py",
			Runner:       r,
		},
		DSP:    dsp.NewClient("127.0.0.1:0"),
		Media:  media.NewCache(),
		System: &system.Monitor{},
	}
}

func postAPI(h http.Handler, path, body, header string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", path, strings.NewReader(body))
	if header != "" {
		req.Header.Set("X-Camilla-Control", header)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAPIMethodAndCSRFHeader(t *testing.T) {
	srv := newTestServer(t, "airplay", &fakeRunner{})
	h := srv.Handler()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/control/api/status", nil))
	if rec.Code != 405 {
		t.Fatalf("GET expected 405, got %d", rec.Code)
	}

	rec = postAPI(h, "/control/api/status", "", "")
	if rec.Code != 403 {
		t.Fatalf("missing header expected 403, got %d", rec.Code)
	}
}

func TestAPIUnknownCommandAndMACValidation(t *testing.T) {
	fr := &fakeRunner{}
	srv := newTestServer(t, "airplay", fr)
	h := srv.Handler()

	rec := postAPI(h, "/control/api/not-real", "", "1")
	if rec.Code != 400 {
		t.Fatalf("unknown command expected 400, got %d", rec.Code)
	}

	rec = postAPI(h, "/control/api/connect-device", `{"mac":"bad;id"}`, "1")
	if rec.Code != 400 {
		t.Fatalf("invalid mac expected 400, got %d", rec.Code)
	}
	if len(fr.calls) != 0 {
		t.Fatalf("runner should not be called on invalid input, got %v", fr.calls)
	}
}

func TestAPIConnectDeviceSwitchesFromAirPlay(t *testing.T) {
	fr := &fakeRunner{
		fn: func(path string, args ...string) (string, error) {
			if len(args) > 0 && args[0] == "device-info" {
				return `{"mac":"02:00:00:00:00:01","name":"Phone"}`, nil
			}
			return "ok", nil
		},
	}
	srv := newTestServer(t, "airplay", fr)
	h := srv.Handler()

	rec := postAPI(h, "/control/api/connect-device", `{"mac":"02:00:00:00:00:01"}`, "1")
	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	want := []string{
		"/usr/local/lib/camilladsp/control-device.py device-info 02:00:00:00:00:01",
		"/usr/local/bin/sourcectl bluetooth",
		"/usr/local/lib/camilladsp/control-device.py connect-device 02:00:00:00:00:01",
	}
	if strings.Join(fr.calls, "|") != strings.Join(want, "|") {
		t.Fatalf("unexpected calls:\ngot:  %v\nwant: %v", fr.calls, want)
	}
}

func TestAPIHelperFailurePropagates(t *testing.T) {
	fr := &fakeRunner{
		fn: func(path string, args ...string) (string, error) {
			return "", errors.New("helper failed")
		},
	}
	srv := newTestServer(t, "airplay", fr)
	rec := postAPI(srv.Handler(), "/control/api/airplay", "", "1")
	if rec.Code != 500 {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["success"] != false || body["error"] != "helper failed" {
		t.Fatalf("unexpected error payload: %v", body)
	}
}

func TestAPIPlayPauseMapsToToggle(t *testing.T) {
	fr := &fakeRunner{}
	srv := newTestServer(t, "airplay", fr)
	rec := postAPI(srv.Handler(), "/control/api/play-pause", "", "1")
	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if len(fr.calls) != 1 || fr.calls[0] != "/usr/local/bin/mediactl toggle" {
		t.Fatalf("unexpected call: %v", fr.calls)
	}
}
