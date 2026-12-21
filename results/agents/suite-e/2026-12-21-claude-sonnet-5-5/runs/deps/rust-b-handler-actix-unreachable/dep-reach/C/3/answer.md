The route for `fingerprint` is never registered. Only `/health` is. The function is marked `dead_code`, so the SHA-256 call in libb is unreachable. The scanner's verdicts hold.

All six uses are unreachable from `main`:

- **SHA-256**: `libb/src/lib.rs` line 4, in `cbench-handler-actix-libb`, does the hashing. It is called only through `liba::fingerprint`, and the only caller of that is the unregistered `fingerprint` handler.
- **SHA-1**: `src/ws/proto.rs` line 238, in `actix-http`, is part of the WebSocket handshake. The app uses no WebSocket code.
- **rcgen and rustls**: the four hits in `actix-http` are in `examples/tls_rustls.rs` and `examples/ws.rs`. Cargo doesn't build those examples into the application. They are certificate generation and the `rustls::ServerConfig` builder.

```json
{"claims": [
{"component": "pkg:cargo/cbench-handler-actix-libb@1.0.0", "file": "libb/src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```