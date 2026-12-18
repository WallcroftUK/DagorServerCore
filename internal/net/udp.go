package net

import (
	"context"
	"net"
	"time"

	"dagorservercore/internal/logging"
)

func ServeUDP(ctx context.Context, conn *net.UDPConn, logDir string, log *logging.Logger) error {
	buf := make([]byte, 65535)
	sessions := make(map[string]*sessionLog)
	defer func() {
		for remote, s := range sessions {
			s.summary("session_close", remote)
			log.Event("session_close", map[string]any{"session_id": s.id, "protocol": "udp", "remote_addr": remote})
		}
	}()
	go func() { <-ctx.Done(); _ = conn.Close() }()
	for {
		n, addr, err := conn.ReadFromUDP(buf)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		data := append([]byte(nil), buf[:n]...)
		remote := addr.String()
		session, ok := sessions[remote]
		if !ok {
			session, err = newSessionLog(logDir)
			if err != nil {
				log.Event("udp_log_error", map[string]any{"remote_addr": remote, "error": err.Error()})
				continue
			}
			sessions[remote] = session
			log.Event("session_open", map[string]any{"session_id": session.id, "protocol": "udp", "remote_addr": remote})
		}
		session.event("udp_datagram", "in", data, map[string]any{"remote_addr": remote, "received_at": time.Now().UTC().Format(time.RFC3339Nano)})
		log.Event("udp_datagram", map[string]any{"session_id": session.id, "remote_addr": remote, "bytes": n, "hex": fmtHex(data), "ascii": ascii(data)})
	}
}
