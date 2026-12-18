package main

import (
	"context"
	"crypto/tls"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"dagorservercore/internal/config"
	"dagorservercore/internal/logging"
	edgenet "dagorservercore/internal/net"
)

func main() {
	path := flag.String("config", "config/server.example.json", "path to server JSON config")
	flag.Parse()
	c, err := config.Load(*path)
	fatalIf(err)
	log, err := logging.New(c.LogDir)
	fatalIf(err)
	defer log.Close()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	open := func(name string, l config.Listener) (net.Listener, bool) {
		if !l.Enabled {
			return nil, false
		}
		ln, e := net.Listen("tcp", net.JoinHostPort(c.BindHost, fmt.Sprint(l.Port)))
		fatalIf(e)
		log.Event("listener_started", map[string]any{"name": name, "address": ln.Addr().String()})
		return ln, true
	}
	var wg sync.WaitGroup
	errCh := make(chan error, 8)
	start := func(fn func() error) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if e := fn(); e != nil {
				select {
				case errCh <- e:
				default:
				}
				cancel()
			}
		}()
	}
	if ln, ok := open("http", c.HTTP); ok {
		srv := &http.Server{Handler: edgenet.NewHTTP(c, log).Handler(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
		start(func() error {
			go func() {
				<-ctx.Done()
				shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				_ = srv.Shutdown(shutdownCtx)
			}()
			e := srv.Serve(ln)
			if e == http.ErrServerClosed {
				return nil
			}
			return e
		})
	}
	cert, key := c.HTTPS.TLSCert, c.HTTPS.TLSKey
	if cert == "" {
		cert = c.WebSocket.TLSCert
	}
	if key == "" {
		key = c.WebSocket.TLSKey
	}
	if (c.HTTPS.Enabled || c.WebSocket.Enabled && c.WebSocket.TLS) && (c.HTTPS.GenerateDevCert || c.WebSocket.GenerateDevCert) {
		cert, key, err = edgenet.EnsureDevCertificate(cert, key)
		fatalIf(err)
		log.Event("dev_certificate_ready", map[string]any{"certificate": cert, "private_key": key})
	}
	var tlsConfig *tls.Config
	if c.HTTPS.Enabled || c.WebSocket.Enabled && c.WebSocket.TLS {
		pair, e := tls.LoadX509KeyPair(cert, key)
		fatalIf(e)
		tlsConfig = &tls.Config{Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS12}
	}
	if ln, ok := open("https", c.HTTPS); ok {
		srv := &http.Server{Handler: edgenet.NewHTTP(c, log).Handler(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, TLSConfig: tlsConfig}
		start(func() error {
			go func() {
				<-ctx.Done()
				shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				_ = srv.Shutdown(shutdownCtx)
			}()
			e := srv.Serve(tls.NewListener(ln, tlsConfig))
			if e == http.ErrServerClosed {
				return nil
			}
			return e
		})
	}
	if ln, ok := open("tcp", c.TCP); ok {
		hb := time.Duration(c.TCP.HeartbeatIntervalSeconds) * time.Second
		start(func() error { return edgenet.ServeTCP(ctx, ln, c.LogDir, log, hb) })
	}
	if ln, ok := open("websocket", c.WebSocket); ok {
		if c.WebSocket.TLS {
			ln = tls.NewListener(ln, tlsConfig)
		}
		hb := time.Duration(c.WebSocket.HeartbeatIntervalSeconds) * time.Second
		start(func() error { return edgenet.StartWebSocket(ctx, ln, c.LogDir, log, hb) })
	}
	if c.UDP.Enabled {
		addr, resolveErr := net.ResolveUDPAddr("udp", net.JoinHostPort(c.BindHost, fmt.Sprint(c.UDP.Port)))
		fatalIf(resolveErr)
		conn, e := net.ListenUDP("udp", addr)
		fatalIf(e)
		log.Event("listener_started", map[string]any{"name": "udp", "address": conn.LocalAddr().String()})
		start(func() error { return edgenet.ServeUDP(ctx, conn, c.LogDir, log) })
	}
	<-ctx.Done()
	wg.Wait()
	select {
	case e := <-errCh:
		if e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
	default:
	}
	log.Event("server_stopped", map[string]any{})
}
func fatalIf(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
