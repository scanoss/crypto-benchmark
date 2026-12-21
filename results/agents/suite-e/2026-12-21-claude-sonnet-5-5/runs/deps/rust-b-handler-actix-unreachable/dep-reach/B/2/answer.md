The inventory lists six cryptographic uses in dependencies, and the scanner marks all six unreachable. I did not trace call paths myself, so the verdicts rest on the scanner's reachability field.

- **actix-http 3.20.0, `examples/tls_rustls.rs` line 46:** `rcgen::generate_simple_self_signed` creates a certificate. It sits in an example file, so it is not on the application's call path.
- **actix-http 3.20.0, `examples/tls_rustls.rs` line 52:** `rustls::ServerConfig::builder` opens a TLS context. It is in the same example file.
- **actix-http 3.20.0, `examples/ws.rs` line 86:** a second `rcgen::generate_simple_self_signed` certificate call, in an example file.
- **actix-http 3.20.0, `examples/ws.rs` line 92:** a second `rustls::ServerConfig::builder` call, also in an example file.
- **actix-http 3.20.0, `src/ws/proto.rs` line 238:** `sha1::Sha1::new` hashes with SHA-1. This is the WebSocket handshake hash. The scanner found no path to it from the entry point.
- **cbench-handler-actix-libb 1.0.0, `src/lib.rs` line 4:** `Sha256::digest` hashes with SHA-256. The scanner found no path to it either.

No dependency cryptography is reachable from the entry point.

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