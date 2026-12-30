The scanner found five cryptographic uses in the dependencies, and none of them is reachable from the application's entry point. All five are in `actix-http` 3.20.0, which the application gets through `actix-web` 4.18.1. I relied on the scanner's reachability call. I couldn't check it against the application's source, because there is no `src` directory at the project path.

**Unreachable:**
- `examples/tls_rustls.rs:46` generates a self-signed certificate with `rcgen`. It is example code, not part of the library.
- `examples/tls_rustls.rs:52` builds a rustls `ServerConfig`, which opens a TLS context. It is also example code.
- `examples/ws.rs:86` generates a self-signed certificate with `rcgen`. It is example code.
- `examples/ws.rs:92` builds a rustls `ServerConfig`. It is example code.
- `src/ws/proto.rs:238` computes a SHA-1 hash with `sha1::Sha1`. This is the WebSocket handshake accept-key hash. The scanner found no path to it from the entry point, which suggests the application doesn't use WebSockets.

**Reachable:** none.

```json
{"claims": [
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```