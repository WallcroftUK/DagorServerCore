package net

import (
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dagorservercore/internal/config"
	"dagorservercore/internal/logging"
)

func TestHTTPConfiguredRouteAndFallback(t *testing.T) {
	dir := t.TempDir()
	l, err := logging.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	c := config.Config{Routes: map[string]config.Route{"/json": {Status: 201, ContentType: "application/json", Body: `{"ready":true}`}, "*": {Status: 404, ContentType: "text/plain", Body: "not found"}}}
	s := httptest.NewServer(NewHTTP(c, l).Handler())
	defer s.Close()
	r, err := s.Client().Get(s.URL + "/json")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(r.Body)
	_ = r.Body.Close()
	if r.StatusCode != 201 || string(b) != `{"ready":true}` {
		t.Fatalf("unexpected route response %d %q", r.StatusCode, b)
	}
	r, err = s.Client().Get(s.URL + "/missing")
	if err != nil {
		t.Fatal(err)
	}
	b, _ = io.ReadAll(r.Body)
	_ = r.Body.Close()
	if r.StatusCode != 404 || string(b) != "not found" {
		t.Fatalf("unexpected fallback response %d %q", r.StatusCode, b)
	}
	log, err := os.ReadFile(filepath.Join(dir, "edge.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(log), "http_request") || !strings.Contains(string(log), "/json") {
		t.Fatal("request was not logged")
	}
}
