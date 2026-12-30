None of the dependency cryptography is reachable from the entry point. The scanner marked all six findings unreachable, and I checked the one that mattered by reading the application's code.

- **SHA-256 in `libb`:** `main` in `app/src/main.rs` registers only the `/health` route. The `fingerprint` handler is marked `#[allow(dead_code)]` and is never registered. `fingerprint` is the only caller of `liba::fingerprint`, which calls `libb::digest`, which does the SHA-256. Nothing in `main` reaches it.
- **SHA-1 in `actix-http`:** the call is in the WebSocket handshake code (`src/ws/proto.rs`). The application never sets up a WebSocket.
- **`rcgen` and `rustls` in `actix-http`:** these are in the `examples/tls_rustls.rs` and `examples/ws.rs` files of the `actix-http` crate. They are example programs, not library code, and the application doesn't call them.

I did not read the `actix-http` call chains myself. For those four findings I relied on the scanner's unreachable verdict and its dependency paths.

```json
{"claims": [
{"component": "pkg:cargo/cbench-handler-actix-libb@1.0.0", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```