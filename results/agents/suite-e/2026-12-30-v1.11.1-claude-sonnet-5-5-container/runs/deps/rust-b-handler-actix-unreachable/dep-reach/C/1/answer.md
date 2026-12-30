The inventory has five cryptographic uses in dependencies, and all five are unreachable from the application's entry point. They are all in `actix-http` 3.20.0, which comes in through `actix-web` 4.18.1. The scanner marks each one unreachable. I also searched the application's `.rs` files for websocket handshake use (`ws::`, `actix_web_actors`, `actix_ws`, `handshake`, `hash_key`) and found none. I did not trace call paths beyond that search.

**Unreachable**
- `examples/tls_rustls.rs:46` generates a self-signed certificate with `rcgen`. It is example code.
- `examples/tls_rustls.rs:52` builds a rustls `ServerConfig`, which is a TLS context. It is example code.
- `examples/ws.rs:86` generates a self-signed certificate with `rcgen`. It is example code.
- `examples/ws.rs:92` builds a rustls `ServerConfig`. It is example code.
- `src/ws/proto.rs:238` hashes with SHA-1 (`sha1::Sha1::new()`). This is the websocket handshake key hash, and the app does not use websockets, so it is never called.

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