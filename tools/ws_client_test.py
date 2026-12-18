#!/usr/bin/env python3
"""Send synthetic requests to the local DagorServerCore edge listeners."""
import argparse
import base64
import http.client
import os
import socket
import ssl
import struct
import sys


def loopback(host: str) -> bool:
    return host in {"localhost", "127.0.0.1", "::1"}


def masked_frame(payload: bytes, opcode: int = 1) -> bytes:
    mask = os.urandom(4)
    size = len(payload)
    if size < 126:
        header = bytes([0x80 | opcode, 0x80 | size])
    elif size <= 65535:
        header = bytes([0x80 | opcode, 0xFE]) + struct.pack("!H", size)
    else:
        header = bytes([0x80 | opcode, 0xFF]) + struct.pack("!Q", size)
    return header + mask + bytes(value ^ mask[i % 4] for i, value in enumerate(payload))


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--host", default="127.0.0.1")
    parser.add_argument("--http-port", type=int, default=18080)
    parser.add_argument("--tcp-port", type=int, default=7853)
    parser.add_argument("--ws-port", type=int, default=8443)
    parser.add_argument("--ws-tls", action="store_true", help="use WSS with an unverified local development certificate")
    args = parser.parse_args()
    if not loopback(args.host):
        parser.error("this synthetic client only connects to loopback addresses")

    conn = http.client.HTTPConnection(args.host, args.http_port, timeout=5)
    conn.request("POST", "/char", body=b'{"probe":"synthetic"}', headers={"Content-Type": "application/json"})
    response = conn.getresponse()
    print(f"HTTP POST /char -> {response.status} {response.read()!r}")
    conn.close()

    with socket.create_connection((args.host, args.tcp_port), timeout=5) as tcp:
        tcp.sendall(b"DGC1\x00synthetic-tcp")
        print("TCP sent 18 synthetic bytes")

    raw = socket.create_connection((args.host, args.ws_port), timeout=5)
    ws = ssl._create_unverified_context().wrap_socket(raw, server_hostname=args.host) if args.ws_tls else raw
    key = base64.b64encode(os.urandom(16)).decode("ascii")
    request = (f"GET / HTTP/1.1\r\nHost: {args.host}:{args.ws_port}\r\nUpgrade: websocket\r\n"
               f"Connection: Upgrade\r\nSec-WebSocket-Key: {key}\r\nSec-WebSocket-Version: 13\r\n\r\n")
    ws.sendall(request.encode("ascii"))
    headers = bytearray()
    while not headers.endswith(b"\r\n\r\n"):
        byte = ws.recv(1)
        if not byte:
            raise ConnectionError("WebSocket closed during handshake")
        headers.extend(byte)
        if len(headers) > 16384:
            raise ConnectionError("WebSocket handshake headers too large")
    if not headers.startswith(b"HTTP/1.1 101"):
        raise ConnectionError(f"WebSocket upgrade failed: {headers.decode('latin1', 'replace')}")
    ws.sendall(masked_frame(b"synthetic-websocket"))
    ws.sendall(masked_frame(b"", opcode=8))
    ws.close()
    print("WebSocket sent synthetic text and close frames")
    print("Inspect .work/logs/edge.jsonl and .work/logs/sessions/ for captured events")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except (OSError, ConnectionError) as exc:
        print(f"local protocol check failed: {exc}", file=sys.stderr)
        raise SystemExit(1)
