I couldn't read the application's own source, so I'm relying on the scanner's reachability results. The scanner found 5 cryptographic uses in dependencies, and all of them are in `actix-http` 3.20.0, which comes in through `actix-web` 4.18.1. It marked every one unreachable from the entry point. I couldn't check that independently, because the shell was denied and a glob of `src/**/*.rs` found no application files.

**Unreachable**
- `examples/tls_rustls.rs:46` generates a self-signed certificate with `rcgen`. It is example code, not library code.
- `examples/tls_rustls.rs:52` builds a rustls `ServerConfig` (TLS). It is example code.
- `examples/ws.rs:86` generates a self-signed certificate with `rcgen`. It is example code.
- `examples/ws.rs:92` builds a rustls `ServerConfig` (TLS). It is example code.
- `src/ws/proto.rs:238` computes SHA-1, the WebSocket handshake accept-key hash. This is library code. It would only run if the application used actix-http's WebSocket handshake, and the scanner found no call path to it.

**Reachable**
- None.

The four `examples/` files are not built into the application, so I'm confident those four are unreachable. The SHA-1 call in `src/ws/proto.rs` is the one to double-check if the application uses WebSockets.

```json
{"claims": [
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```