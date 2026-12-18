package net

import (
	"context"
	"io"
	"net"
	"sync"
	"time"

	"dagorservercore/internal/logging"
)

func ServeTCP(ctx context.Context, ln net.Listener, logDir string, log *logging.Logger, heartbeat time.Duration) error {
	connections := newConnectionSet()
	var sessions sync.WaitGroup
	defer sessions.Wait()
	defer connections.closeAll()
	go func() { <-ctx.Done(); _ = ln.Close() }()
	for {
		c, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		if !connections.add(c) {
			continue
		}
		sessions.Add(1)
		go func() { defer sessions.Done(); defer connections.remove(c); handleTCP(ctx, c, logDir, log, heartbeat) }()
	}
}
func handleTCP(ctx context.Context, c net.Conn, logDir string, log *logging.Logger, heartbeat time.Duration) {
	s, err := newSessionLog(logDir)
	if err != nil {
		_ = c.Close()
		return
	}
	remote := c.RemoteAddr().String()
	log.Event("session_open", map[string]any{"session_id": s.id, "protocol": "tcp", "remote_addr": remote})
	if tc, ok := c.(*net.TCPConn); ok {
		_ = tc.SetKeepAlive(true)
		if heartbeat > 0 {
			_ = tc.SetKeepAlivePeriod(heartbeat)
		}
	}
	defer func() {
		_ = c.Close()
		s.summary("session_close", remote)
		log.Event("session_close", map[string]any{"session_id": s.id, "protocol": "tcp", "remote_addr": remote, "bytes_in": s.in, "bytes_out": s.out})
	}()
	buf := make([]byte, 32*1024)
	for {
		_ = c.SetReadDeadline(time.Now().Add(24 * time.Hour))
		n, e := c.Read(buf)
		if n > 0 {
			data := append([]byte(nil), buf[:n]...)
			s.event("tcp_data", "in", data, nil)
			log.Event("tcp_frame", map[string]any{"session_id": s.id, "direction": "in", "hex": fmtHex(data), "ascii": ascii(data)})
		}
		if e != nil {
			if e != io.EOF && ctx.Err() == nil {
				log.Event("tcp_error", map[string]any{"session_id": s.id, "error": e.Error()})
			}
			return
		}
		select {
		case <-ctx.Done():
			return
		default:
		}
	}
}
func fmtHex(b []byte) string {
	const digits = "0123456789abcdef"
	out := make([]byte, len(b)*2)
	for i, v := range b {
		out[i*2] = digits[v>>4]
		out[i*2+1] = digits[v&15]
	}
	return string(out)
}
