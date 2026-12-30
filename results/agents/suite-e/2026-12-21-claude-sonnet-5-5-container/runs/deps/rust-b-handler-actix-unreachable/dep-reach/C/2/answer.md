The inventory reports six cryptographic uses in dependencies, and the scanner marks all six unreachable from the application's entry point. I did not verify that against the source myself, so these verdicts are the scanner's.

- **`actix-http` 3.20.0, `examples/tls_rustls.rs`:** line 46 generates a self-signed certificate with rcgen, and line 52 opens a rustls `ServerConfig`. Both sit in an example program, not in library code.
- **`actix-http` 3.20.0, `examples/ws.rs`:** line 86 generates a self-signed certificate with rcgen, and line 92 opens a rustls `ServerConfig`. This is also an example program.
- **`actix-http` 3.20.0, `src/ws/proto.rs`:** line 238 computes a SHA-1 hash, which is the WebSocket handshake accept-key hash. The scanner found no call path to it from the entry point.
- **`cbench-handler-actix-libb` 1.0.0, `src/lib.rs`:** line 4 computes a SHA-256 digest. The scanner found no call path to it either.

```json
{"claims": [
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:cargo/cbench-handler-actix-libb@1.0.0", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}
]}
```