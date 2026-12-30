The inventory has five cryptographic uses in dependencies. All five are in `actix-http` 3.20.0, which comes in through `actix-web` 4.18.1. The scanner marks every one as unreachable from the application's entry point. I took that reachability result from the scanner. I did not trace the call paths myself.

**Unreachable**
- `examples/tls_rustls.rs:46` calls `rcgen::generate_simple_self_signed`, which generates a self-signed certificate. It is example code.
- `examples/tls_rustls.rs:52` calls `rustls::ServerConfig::builder`, which opens a TLS server configuration. It is example code.
- `examples/ws.rs:86` calls `rcgen::generate_simple_self_signed`, which generates a self-signed certificate. It is example code.
- `examples/ws.rs:92` calls `rustls::ServerConfig::builder`, which opens a TLS server configuration. It is example code.
- `src/ws/proto.rs:238` creates a `sha1::Sha1` hasher. This is the WebSocket handshake hash. The scanner found no call path to it from the entry point.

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