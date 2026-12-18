package config

import "testing"

func validConfig() Config {
	return Config{BindHost: "127.0.0.1", LogDir: ".work/logs", HTTP: Listener{Enabled: true, Port: 8080}, Routes: map[string]Route{"/char": {Status: 200, ContentType: "application/json"}, "*": {Status: 404, ContentType: "application/json"}}}
}
func TestValidateAcceptsLocalConfig(t *testing.T) {
	if err := validConfig().Validate(); err != nil {
		t.Fatal(err)
	}
}
func TestValidateRequiresFallback(t *testing.T) {
	c := validConfig()
	delete(c.Routes, "*")
	if err := c.Validate(); err == nil {
		t.Fatal("expected missing fallback to fail")
	}
}
func TestValidateRejectsPortConflict(t *testing.T) {
	c := validConfig()
	c.WebSocket = Listener{Enabled: true, Port: c.HTTP.Port}
	if err := c.Validate(); err == nil {
		t.Fatal("expected port conflict to fail")
	}
}
func TestValidateRejectsBadBase64(t *testing.T) {
	c := validConfig()
	c.Routes["/char"] = Route{Status: 200, ContentType: "application/octet-stream", BodyBase64: "!!!"}
	if err := c.Validate(); err == nil {
		t.Fatal("expected invalid base64 to fail")
	}
}
