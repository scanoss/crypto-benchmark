I found one reachable use and five unreachable ones. The scanner marked all five of its findings unreachable. I added the reachable one myself after reading the application's source.

**Reachable**
- `main` starts an actix `HttpServer` with a `/fingerprint` route.
- Unless the app is started with `serve`, `main` sends itself one request to `/fingerprint?data=hello`. Either way, the handler `fingerprint` runs.
- That handler calls `cbench_handler_actix_liba::fingerprint`, which calls `cbench_handler_actix_libb::digest`.
- `digest` computes `Sha256::digest(data)` in `libb/src/lib.rs`, line 4. This is the only cryptography the application reaches. The scanner did not list it.
- `libb` is a path dependency of the application, so I counted it as a dependency rather than the application's own code.

**Unreachable (all in `actix-http` 3.20.0)**
- `examples/tls_rustls.rs` line 46 generates a self-signed certificate with rcgen. Line 52 builds a rustls `ServerConfig`. This is example code, and the application never calls it.
- `examples/ws.rs` line 86 generates a self-signed certificate with rcgen. Line 92 builds a rustls `ServerConfig`. This is also example code.
- `src/ws/proto.rs` line 238 computes SHA-1, which is the WebSocket handshake key hash. The application registers no WebSocket route, and its source has no WebSocket or TLS code. I did not trace the call path inside `actix-http`, so this rests on the scanner's result plus that check of the application's source.

```json
{"claims": [
{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```