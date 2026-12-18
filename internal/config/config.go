package config

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
)

type Listener struct {
	Enabled                  bool   `json:"enabled"`
	Port                     int    `json:"port"`
	TLS                      bool   `json:"tls,omitempty"`
	TLSCert                  string `json:"tls_cert,omitempty"`
	TLSKey                   string `json:"tls_key,omitempty"`
	GenerateDevCert          bool   `json:"generate_dev_cert,omitempty"`
	HeartbeatIntervalSeconds int    `json:"heartbeat_interval_seconds,omitempty"`
}
type Route struct {
	Status      int    `json:"status"`
	ContentType string `json:"content_type"`
	Body        string `json:"body,omitempty"`
	BodyBase64  string `json:"body_base64,omitempty"`
}
type Config struct {
	BindHost  string           `json:"bind_host"`
	LogDir    string           `json:"log_dir"`
	HTTP      Listener         `json:"http"`
	HTTPS     Listener         `json:"https"`
	TCP       Listener         `json:"tcp"`
	WebSocket Listener         `json:"websocket"`
	UDP       Listener         `json:"udp"`
	Routes    map[string]Route `json:"routes"`
}

func Load(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var c Config
	d := json.NewDecoder(strings.NewReader(string(b)))
	d.DisallowUnknownFields()
	if err := d.Decode(&c); err != nil {
		return c, fmt.Errorf("decode config: %w", err)
	}
	if err := c.Validate(); err != nil {
		return c, err
	}
	return c, nil
}

func (c Config) Validate() error {
	if c.BindHost == "" {
		return errors.New("bind_host is required")
	}
	if net.ParseIP(c.BindHost) == nil && c.BindHost != "localhost" {
		return fmt.Errorf("bind_host must be an IP address or localhost: %q", c.BindHost)
	}
	if c.LogDir == "" {
		return errors.New("log_dir is required")
	}
	for name, l := range map[string]Listener{"http": c.HTTP, "https": c.HTTPS, "tcp": c.TCP, "websocket": c.WebSocket, "udp": c.UDP} {
		if !l.Enabled {
			continue
		}
		if l.Port < 1 || l.Port > 65535 {
			return fmt.Errorf("%s port must be between 1 and 65535", name)
		}
		if l.HeartbeatIntervalSeconds < 0 {
			return fmt.Errorf("%s heartbeat interval cannot be negative", name)
		}
	}
	if c.HTTPS.Enabled || (c.WebSocket.Enabled && c.WebSocket.TLS) {
		cert, key := c.HTTPS.TLSCert, c.HTTPS.TLSKey
		if cert == "" {
			cert = c.WebSocket.TLSCert
		}
		if key == "" {
			key = c.WebSocket.TLSKey
		}
		generate := c.HTTPS.GenerateDevCert || c.WebSocket.GenerateDevCert
		if !generate && (cert == "" || key == "") {
			return errors.New("TLS listeners require tls_cert and tls_key, or generate_dev_cert=true")
		}
	}
	ports := map[int]string{}
	for name, l := range map[string]Listener{"http": c.HTTP, "https": c.HTTPS, "tcp": c.TCP, "websocket": c.WebSocket} {
		if !l.Enabled {
			continue
		}
		if previous, ok := ports[l.Port]; ok {
			return fmt.Errorf("%s and %s cannot share port %d", previous, name, l.Port)
		}
		ports[l.Port] = name
	}
	if _, ok := c.Routes["*"]; !ok {
		return errors.New(`routes must define a "*" fallback`)
	}
	for p, r := range c.Routes {
		if p != "*" && (!strings.HasPrefix(p, "/") || strings.ContainsAny(p, "?#")) {
			return fmt.Errorf("invalid route path %q", p)
		}
		if r.Status < 100 || r.Status > 599 {
			return fmt.Errorf("route %q has invalid HTTP status", p)
		}
		if r.ContentType == "" {
			return fmt.Errorf("route %q is missing content_type", p)
		}
		if r.BodyBase64 != "" {
			if _, err := base64.StdEncoding.DecodeString(r.BodyBase64); err != nil {
				return fmt.Errorf("route %q has invalid body_base64", p)
			}
		}
	}
	return nil
}
