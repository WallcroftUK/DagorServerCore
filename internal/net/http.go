package net

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"dagorservercore/internal/config"
	"dagorservercore/internal/logging"
)

type HTTPService struct {
	cfg config.Config
	log *logging.Logger
}

func NewHTTP(c config.Config, l *logging.Logger) *HTTPService { return &HTTPService{cfg: c, log: l} }
func (s *HTTPService) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8<<20))
		if err != nil {
			http.Error(w, "request body too large or unreadable", http.StatusRequestEntityTooLarge)
			return
		}
		headers := make(map[string][]string, len(r.Header))
		for k, v := range r.Header {
			headers[k] = v
		}
		s.log.Event("http_request", map[string]any{"method": r.Method, "uri": r.RequestURI, "remote_addr": r.RemoteAddr, "headers": headers, "body_base64": base64.StdEncoding.EncodeToString(body), "body_text": string(body)})
		route, ok := s.cfg.Routes[r.URL.Path]
		if !ok {
			route = s.cfg.Routes["*"]
		}
		payload := []byte(route.Body)
		if route.BodyBase64 != "" {
			if decoded, e := base64.StdEncoding.DecodeString(route.BodyBase64); e == nil {
				payload = decoded
			} else {
				http.Error(w, "invalid configured base64 response", 500)
				return
			}
		}
		w.Header().Set("Content-Type", route.ContentType)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(route.Status)
		_, _ = w.Write(payload)
		s.log.Event("http_response", map[string]any{"method": r.Method, "path": r.URL.Path, "status": route.Status, "bytes": len(payload), "duration_ms": time.Since(started).Milliseconds()})
	})
}
func DecodeRouteBody(route config.Route) ([]byte, error) {
	if route.BodyBase64 == "" {
		return []byte(route.Body), nil
	}
	return base64.StdEncoding.DecodeString(route.BodyBase64)
}
func JSONBody(v any) []byte           { b, _ := json.Marshal(v); return b }
func NormalizePath(u *url.URL) string { return strings.TrimSuffix(u.Path, "/") }
