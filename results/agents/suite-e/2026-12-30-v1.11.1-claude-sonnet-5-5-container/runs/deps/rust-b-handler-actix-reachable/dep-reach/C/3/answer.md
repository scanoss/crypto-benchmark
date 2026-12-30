The scanner found five cryptographic uses in the dependencies, all in `actix-http` 3.20.0, and it marks every one unreachable from the entry point. I did not trace call paths myself. I ran one search of the project for WebSocket use (`hash_key`, `ws::`, `actix-ws`, `actix_ws`) and it found nothing, which fits the SHA-1 result below.

- **`examples/tls_rustls.rs` line 46:** `rcgen::generate_simple_self_signed`, which generates a self-signed certificate. This is example code, so it is unreachable.
- **`examples/tls_rustls.rs` line 52:** `rustls::ServerConfig::builder`, which sets up a TLS server context. This is example code, so it is unreachable.
- **`examples/ws.rs` line 86:** `rcgen::generate_simple_self_signed`, again in example code, so it is unreachable.
- **`examples/ws.rs` line 92:** `rustls::ServerConfig::builder`, again in example code, so it is unreachable.
- **`src/ws/proto.rs` line 238:** `sha1::Sha1::new()`, the SHA-1 hash used in the WebSocket handshake. The scanner marks it unreachable, and my search found no WebSocket use in the project, so I agree.

None of the five is reachable, so the application reaches no dependency cryptography from its entry point.

```json
{"claims": [
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```