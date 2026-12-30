The inventory lists five cryptographic uses in the dependencies. All of them are in `actix-http` 3.20.0, which the application gets through `actix-web` 4.18.1. The scanner marks every one as unreachable from the entry point, so none has a call path from it. I relied on that flag and did not trace the call paths myself.

- **Example programs:** `examples/tls_rustls.rs` (lines 46 and 52) and `examples/ws.rs` (lines 86 and 92) generate a self-signed certificate with `rcgen` and open a `rustls` server config. These are example binaries, not part of the application's call graph.
- **SHA-1 in `src/ws/proto.rs`:** line 238 creates a SHA-1 hasher. The WebSocket handshake normally uses it, but the scanner found no path to it from the application.

No dependency cryptography was found to be reachable.

```json
{"claims": [
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```