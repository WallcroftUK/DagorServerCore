package net

import (
	"bufio"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"dagorservercore/internal/logging"
)

const maxWSFrame = 16 << 20

func webSocketHandler(logDir string, log *logging.Logger, heartbeat time.Duration, connections *connectionSet) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") || !strings.Contains(strings.ToLower(r.Header.Get("Connection")), "upgrade") || r.Header.Get("Sec-WebSocket-Version") != "13" {
			http.Error(w, "websocket upgrade required", http.StatusBadRequest)
			return
		}
		key := r.Header.Get("Sec-WebSocket-Key")
		if key == "" {
			http.Error(w, "missing websocket key", 400)
			return
		}
		h, ok := w.(http.Hijacker)
		if !ok {
			http.Error(w, "hijacking unavailable", 500)
			return
		}
		conn, rw, err := h.Hijack()
		if err != nil {
			return
		}
		sum := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
		accept := base64.StdEncoding.EncodeToString(sum[:])
		_, err = fmt.Fprintf(rw, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", accept)
		if err == nil {
			err = rw.Flush()
		}
		if err != nil {
			_ = conn.Close()
			return
		}
		if !connections.add(conn) {
			return
		}
		go func() { defer connections.remove(conn); handleWS(conn, rw.Reader, logDir, log, heartbeat) }()
	})
}
func handleWS(c net.Conn, br *bufio.Reader, logDir string, log *logging.Logger, heartbeat time.Duration) {
	s, err := newSessionLog(logDir)
	if err != nil {
		_ = c.Close()
		return
	}
	remote := c.RemoteAddr().String()
	log.Event("session_open", map[string]any{"session_id": s.id, "protocol": "websocket", "remote_addr": remote})
	var writeMu sync.Mutex
	done := make(chan struct{})
	defer func() {
		close(done)
		_ = c.Close()
		writeMu.Lock()
		writeMu.Unlock()
		s.summary("session_close", remote)
		log.Event("session_close", map[string]any{"session_id": s.id, "protocol": "websocket", "remote_addr": remote})
	}()
	write := func(op byte, p []byte) error {
		frame, e := encodeWSFrame(op, p)
		if e != nil {
			return e
		}
		writeMu.Lock()
		defer writeMu.Unlock()
		if e = c.SetWriteDeadline(time.Now().Add(10 * time.Second)); e != nil {
			return e
		}
		_, e = c.Write(frame)
		if e == nil {
			s.event("websocket_frame", "out", frame, map[string]any{"opcode": op, "payload_hex": fmtHex(p), "payload_ascii": ascii(p)})
		}
		return e
	}
	if heartbeat > 0 {
		go func() {
			t := time.NewTicker(heartbeat)
			defer t.Stop()
			for {
				select {
				case <-done:
					return
				case <-t.C:
					if write(9, []byte("ping")) != nil {
						return
					}
				}
			}
		}()
	}
	for {
		_ = c.SetReadDeadline(time.Now().Add(24 * time.Hour))
		fin, op, p, frame, e := readWSFrame(br)
		if e != nil {
			if e != io.EOF {
				log.Event("websocket_error", map[string]any{"session_id": s.id, "error": e.Error()})
			}
			return
		}
		s.event("websocket_frame", "in", frame, map[string]any{"opcode": op, "fin": fin, "payload_hex": fmtHex(p), "payload_ascii": ascii(p)})
		log.Event("websocket_frame", map[string]any{"session_id": s.id, "direction": "in", "opcode": op, "hex": fmtHex(frame), "ascii": ascii(frame)})
		switch op {
		case 8:
			_ = write(8, p)
			return
		case 9:
			if write(10, p) != nil {
				return
			}
		case 10:
		default: /* Echo is deliberately omitted; handlers can be registered later. */
		}
	}
}
func readWSFrame(r io.Reader) (bool, byte, []byte, []byte, error) {
	h := make([]byte, 2)
	if _, e := io.ReadFull(r, h); e != nil {
		return false, 0, nil, nil, e
	}
	fin := h[0]&0x80 != 0
	if h[0]&0x70 != 0 {
		return false, 0, nil, nil, fmt.Errorf("unsupported websocket RSV bits")
	}
	op := h[0] & 0x0f
	masked := h[1]&0x80 != 0
	n := uint64(h[1] & 0x7f)
	if n == 126 {
		b := make([]byte, 2)
		if _, e := io.ReadFull(r, b); e != nil {
			return false, 0, nil, nil, e
		}
		n = uint64(binary.BigEndian.Uint16(b))
	} else if n == 127 {
		b := make([]byte, 8)
		if _, e := io.ReadFull(r, b); e != nil {
			return false, 0, nil, nil, e
		}
		n = binary.BigEndian.Uint64(b)
	}
	if n > maxWSFrame {
		return false, 0, nil, nil, fmt.Errorf("websocket frame exceeds limit")
	}
	if !masked {
		return false, 0, nil, nil, fmt.Errorf("client websocket frame must be masked")
	}
	mask := make([]byte, 4)
	if _, e := io.ReadFull(r, mask); e != nil {
		return false, 0, nil, nil, e
	}
	p := make([]byte, int(n))
	if _, e := io.ReadFull(r, p); e != nil {
		return false, 0, nil, nil, e
	}
	for i := range p {
		p[i] ^= mask[i%4]
	}
	frame := append(append([]byte{}, h...), mask...)
	frame = append(frame, p...)
	return fin, op, p, frame, nil
}
func encodeWSFrame(op byte, p []byte) ([]byte, error) {
	if len(p) > maxWSFrame {
		return nil, fmt.Errorf("outgoing frame exceeds limit")
	}
	h := []byte{0x80 | op}
	n := len(p)
	if n < 126 {
		h = append(h, byte(n))
	} else if n <= 65535 {
		h = append(h, 126, byte(n>>8), byte(n))
	} else {
		h = append(h, 127, 0, 0, 0, 0, byte(uint64(n)>>24), byte(uint64(n)>>16), byte(n>>8), byte(n))
	}
	return append(h, p...), nil
}
func StartWebSocket(ctx context.Context, ln net.Listener, logDir string, log *logging.Logger, heartbeat time.Duration) error {
	connections := newConnectionSet()
	srv := &http.Server{Handler: webSocketHandler(logDir, log, heartbeat, connections), ReadHeaderTimeout: 5 * time.Second}
	go func() { <-ctx.Done(); _ = srv.Shutdown(context.Background()); connections.closeAll() }()
	err := srv.Serve(ln)
	connections.closeAll()
	connections.wait()
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}
