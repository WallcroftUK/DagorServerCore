# Local server architecture

DagorServerCore is a generic local test server. It does not load third-party game files or contact external services. The Go edge process handles HTTP, HTTPS, raw TCP, WebSocket, and optional UDP traffic. The independent C++20 `dagor_proto` library provides reusable packet primitives and a C ABI for future integration.

## Layout

- `cmd/edge/`: process startup, signals, listener lifecycle.
- `internal/config/`: strict JSON decoding and startup validation.
- `internal/logging/`: synchronized stdout and JSONL event log.
- `internal/net/`: HTTP routes, TCP/UDP listeners, WebSocket framing, session logs, development TLS certificate generation.
- `src/proto/`: endian-safe byte IO, length framing, TLV, varints, dispatch interface, packet dumper, and C ABI.
- `tools/ws_client_test.py`: synthetic loopback HTTP, TCP, and WebSocket traffic.
- `config/server.example.json`: local bind addresses, listener ports, routes, and response stubs.

## Run the Go edge

Requires Go 1.22 or newer. Build from the repository root:

```powershell
go build -o .work/bin/edge.exe ./cmd/edge
```

Run the built executable with:

```powershell
./.work/bin/edge.exe -config config/server.example.json
```

For quick iteration, `go run ./cmd/edge -config config/server.example.json` starts it without producing a separate binary.

The example binds to `127.0.0.1`: HTTP on `18080`, raw TCP on `7853`, and WebSocket on `8443`. HTTPS and UDP are disabled by default. Routes are exact path matches; `*` is the fallback. `body` sends UTF-8 bytes, while `body_base64` supports binary response bodies. Request bodies are capped at 8 MiB.

To enable HTTPS or WSS, set the relevant listener `enabled` flag and provide `tls_cert` and `tls_key` in that listener's config. For local development only, set that listener's `generate_dev_cert: true` to create a self-signed certificate under `.work/tls/` when paths are omitted. If both TLS listeners are enabled, they share the HTTPS listener's certificate settings. Browsers and clients will not trust the development certificate unless explicitly configured for the local test. Do not expose this development service to an untrusted network.

Press Ctrl+C to stop the edge. SIGINT and SIGTERM trigger graceful HTTP shutdown and close active TCP/WebSocket sessions. The event log is `.work/logs/edge.jsonl`; each TCP or WebSocket session gets a `.work/logs/sessions/<session_id>.log` file containing captured bytes/frame hex and ASCII, uptime, and byte counters. Raw TCP log entries are socket read chunks, since raw TCP does not preserve application message boundaries. HTTP request events include method, request URI, remote address, headers, and body in base64 plus text form.

## Build and verify C++

Requires CMake 3.20+ and a C++20 compiler:

```powershell
cmake -S . -B .work/build
cmake --build .work/build --config Release
ctest --test-dir .work/build -C Release --output-on-failure
```

`proto_bench --self-test` performs a small framing round-trip check. Running `proto_bench` without arguments performs a simple encode/decode throughput loop and prints a packet dump. `dagor_proto` is a static library; `include/dagor_proto_c.h` exposes caller-owned buffer APIs for later cgo integration.

## Exercise the local listeners

Start the Go process, then in another terminal run:

```powershell
python tools/ws_client_test.py
```

The script sends synthetic payloads only to loopback. Review `.work/logs/edge.jsonl` and the session logs for captured HTTP requests, TCP data, WebSocket frames, and session summaries.
