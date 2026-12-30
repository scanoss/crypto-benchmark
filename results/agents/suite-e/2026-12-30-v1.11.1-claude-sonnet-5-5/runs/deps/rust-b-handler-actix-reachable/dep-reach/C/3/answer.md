The scanner found five cryptographic uses in the dependencies. All of them are in `actix-http` 3.20.0, which `actix-web` 4.18.1 pulls in. The scanner marks every one as unreachable from the application's entry point. I did not check the call paths myself, so these verdicts are the scanner's.

- **Example programs:** `examples/tls_rustls.rs` and `examples/ws.rs` each generate a self-signed certificate with rcgen. Each also builds a rustls `ServerConfig`. Examples are separate binaries, so the application's entry point never runs them.
- **WebSocket handshake hash:** `src/ws/proto.rs` line 238 creates a SHA-1 hasher. The scanner found no call path from the entry point to it.

```json
{"claims": [
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```