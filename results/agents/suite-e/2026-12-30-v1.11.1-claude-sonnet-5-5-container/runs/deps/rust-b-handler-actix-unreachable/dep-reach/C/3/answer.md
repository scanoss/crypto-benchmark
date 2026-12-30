The scanner found five cryptographic uses in dependencies. All five are in `actix-http` 3.20.0, which the application pulls in through `actix-web` 4.18.1. The scanner marks all five unreachable from the application's entry point. I relied on that reachability result and did not read the source or trace the call paths myself.

- **`examples/tls_rustls.rs` line 46:** `rcgen` generates a self-signed certificate. This is example code, not library code.
- **`examples/tls_rustls.rs` line 52:** `rustls::ServerConfig::builder` opens a TLS server context. This is also example code.
- **`examples/ws.rs` line 86:** `rcgen` generates a self-signed certificate.
- **`examples/ws.rs` line 92:** `rustls::ServerConfig::builder` opens a TLS server context.
- **`src/ws/proto.rs` line 238:** `sha1::Sha1::new()` creates a SHA-1 hasher. This is the WebSocket handshake accept-key hash. It is library code, but the scanner found no call path to it from the entry point.

None of the dependency cryptography is reachable. The algorithm field is "unknown" for the `rcgen` and `rustls` findings because those calls don't fix an algorithm.

```json
{"claims": [
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```