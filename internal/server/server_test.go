package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/18710603308/thincloud-console/internal/config"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	t.Setenv("THINCLOUD_CONFIG_DIR", t.TempDir())
	static := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<title>t</title>")},
	}
	return New(config.New(), static)
}

func doReq(t *testing.T, s *Server, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *strings.Reader
	if body != "" {
		reader = strings.NewReader(body)
	} else {
		reader = strings.NewReader("")
	}
	req := httptest.NewRequest(method, target, reader)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	s.Router().ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	s := newTestServer(t)
	rec := doReq(t, s, "GET", "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if out["ok"] != true {
		t.Errorf("body = %s", rec.Body.String())
	}
}

func TestProfileRoundTripAndMask(t *testing.T) {
	s := newTestServer(t)

	body := `{"kind":"mysql","host":"127.0.0.1","port":3306,"user":"dev","password":"secret","database":"app"}`
	rec := doReq(t, s, "PUT", "/api/profiles/dev", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d body=%s", rec.Code, rec.Body.String())
	}

	rec = doReq(t, s, "GET", "/api/profiles", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d", rec.Code)
	}
	var out struct {
		Ok       bool `json:"ok"`
		Profiles map[string]struct {
			Password string `json:"password"`
			User     string `json:"user"`
		} `json:"profiles"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if out.Profiles["dev"].Password != "********" {
		t.Errorf("password not masked: %q", out.Profiles["dev"].Password)
	}
	if out.Profiles["dev"].User != "dev" {
		t.Errorf("user lost: %+v", out.Profiles["dev"])
	}
}

func TestStaticIndexAndMissing(t *testing.T) {
	s := newTestServer(t)
	rec := doReq(t, s, "GET", "/", "")
	if rec.Code != http.StatusOK || rec.Body.String() != "<title>t</title>" {
		t.Errorf("index = %d %s", rec.Code, rec.Body.String())
	}
	rec = doReq(t, s, "GET", "/nope.js", "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("missing asset status = %d", rec.Code)
	}
}

func TestCreateSessionRejectsEmpty(t *testing.T) {
	s := newTestServer(t)
	rec := doReq(t, s, "POST", "/api/sessions", `{}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}
