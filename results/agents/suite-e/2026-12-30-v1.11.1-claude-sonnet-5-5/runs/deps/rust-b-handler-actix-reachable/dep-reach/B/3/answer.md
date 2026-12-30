The inventory has five cryptographic uses in dependencies. All of them are in `actix-http` 3.20.0, which comes in through `actix-web` 4.18.1. The scanner marks all five unreachable from the application's entry point, so none is reachable. I relied on that call-path analysis and didn't trace the paths myself.

- **`examples/tls_rustls.rs` line 46:** `rcgen::generate_simple_self_signed` creates a self-signed certificate. It's in an example file, so it's unreachable.
- **`examples/tls_rustls.rs` line 52:** `rustls::ServerConfig::builder` opens a TLS server context. It's also in an example file and unreachable.
- **`examples/ws.rs` line 86:** `rcgen::generate_simple_self_signed` creates a self-signed certificate. It's unreachable.
- **`examples/ws.rs` line 92:** `rustls::ServerConfig::builder` opens a TLS server context. It's unreachable.
- **`src/ws/proto.rs` line 238:** `sha1::Sha1::new` starts a SHA-1 hash. The inventory reports no call path to it from the application. I didn't check whether it's the WebSocket handshake accept-key hash.

```json
{"claims": [
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```