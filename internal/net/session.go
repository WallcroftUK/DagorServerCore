package net

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

var sessionCounter atomic.Uint64

type sessionLog struct {
	mu      sync.Mutex
	file    *os.File
	id      string
	started time.Time
	in, out uint64
}

type connectionSet struct {
	mu     sync.Mutex
	values map[net.Conn]struct{}
	closed bool
	wg     sync.WaitGroup
}

func newConnectionSet() *connectionSet { return &connectionSet{values: make(map[net.Conn]struct{})} }
func (s *connectionSet) add(c net.Conn) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		_ = c.Close()
		return false
	}
	s.values[c] = struct{}{}
	s.wg.Add(1)
	return true
}
func (s *connectionSet) remove(c net.Conn) {
	s.mu.Lock()
	delete(s.values, c)
	s.mu.Unlock()
	s.wg.Done()
}
func (s *connectionSet) closeAll() {
	s.mu.Lock()
	s.closed = true
	conns := make([]net.Conn, 0, len(s.values))
	for c := range s.values {
		conns = append(conns, c)
	}
	s.mu.Unlock()
	for _, c := range conns {
		_ = c.Close()
	}
}
func (s *connectionSet) wait() { s.wg.Wait() }

func newSessionLog(dir string) (*sessionLog, error) {
	if err := os.MkdirAll(filepath.Join(dir, "sessions"), 0755); err != nil {
		return nil, err
	}
	id := fmt.Sprintf("%s-%06d", time.Now().UTC().Format("20060102T150405.000000000"), sessionCounter.Add(1))
	f, err := os.OpenFile(filepath.Join(dir, "sessions", id+".log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	return &sessionLog{file: f, id: id, started: time.Now()}, nil
}
func (s *sessionLog) event(kind, direction string, p []byte, extra map[string]any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if direction == "in" {
		s.in += uint64(len(p))
	}
	if direction == "out" {
		s.out += uint64(len(p))
	}
	fields := map[string]any{"time": time.Now().UTC().Format(time.RFC3339Nano), "session_id": s.id, "kind": kind, "direction": direction, "length": len(p), "hex": hex.EncodeToString(p), "ascii": ascii(p), "uptime_ms": time.Since(s.started).Milliseconds(), "bytes_in": s.in, "bytes_out": s.out}
	for k, v := range extra {
		fields[k] = v
	}
	b, _ := json.Marshal(fields)
	if s.file != nil {
		_, _ = s.file.Write(append(b, '\n'))
	}
}
func (s *sessionLog) summary(kind, remote string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, _ := json.Marshal(map[string]any{"time": time.Now().UTC().Format(time.RFC3339Nano), "session_id": s.id, "kind": kind, "remote_addr": remote, "uptime_ms": time.Since(s.started).Milliseconds(), "bytes_in": s.in, "bytes_out": s.out})
	if s.file != nil {
		_, _ = s.file.Write(append(b, '\n'))
		_ = s.file.Close()
		s.file = nil
	}
}
func ascii(p []byte) string {
	b := make([]byte, len(p))
	for i, c := range p {
		if c >= 32 && c < 127 {
			b[i] = c
		} else {
			b[i] = '.'
		}
	}
	return string(b)
}
