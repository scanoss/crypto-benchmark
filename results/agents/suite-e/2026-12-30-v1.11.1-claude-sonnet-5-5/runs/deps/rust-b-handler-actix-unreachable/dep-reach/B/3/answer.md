The inventory has five cryptographic uses, all in `actix-http` 3.20.0, which the application pulls in through `actix-web` 4.18.1. The scanner marks every one as unreachable from the application's entry point. I didn't trace call paths myself, so that status is the scanner's.

- **`examples/tls_rustls.rs`, line 46:** `rcgen::generate_simple_self_signed` creates a self-signed certificate. This is example code.
- **`examples/tls_rustls.rs`, line 52:** `rustls::ServerConfig::builder` opens a TLS server configuration. This is example code.
- **`examples/ws.rs`, line 86:** `rcgen::generate_simple_self_signed` creates a self-signed certificate. This is example code.
- **`examples/ws.rs`, line 92:** `rustls::ServerConfig::builder` opens a TLS server configuration. This is example code.
- **`src/ws/proto.rs`, line 238:** `sha1::Sha1::new()` starts a SHA-1 hash. This is the library's own WebSocket protocol code.

The SHA-1 use is the only one in the library code itself. It sits in the WebSocket protocol module, and the scanner found no call path to it.

```json
{"claims": [
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```