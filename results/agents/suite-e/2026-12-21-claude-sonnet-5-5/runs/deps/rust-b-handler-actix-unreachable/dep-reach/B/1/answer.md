The inventory lists six cryptographic uses in dependencies, and the scanner marks all six unreachable from the entry point. I took that reachability from the inventory and didn't re-check the call paths myself.

- **actix-http 3.20.0, `examples/tls_rustls.rs` line 46:** `rcgen::generate_simple_self_signed` creates a self-signed certificate. It is unreachable. It sits in an example file.
- **actix-http 3.20.0, `examples/tls_rustls.rs` line 52:** `rustls::ServerConfig::builder` opens a TLS server context. It is unreachable. It sits in an example file.
- **actix-http 3.20.0, `examples/ws.rs` line 86:** `rcgen::generate_simple_self_signed` creates a self-signed certificate. It is unreachable. It sits in an example file.
- **actix-http 3.20.0, `examples/ws.rs` line 92:** `rustls::ServerConfig::builder` opens a TLS server context. It is unreachable. It sits in an example file.
- **actix-http 3.20.0, `src/ws/proto.rs` line 238:** `sha1::Sha1::new` starts a SHA-1 hash. It is unreachable. The code is in the WebSocket protocol module.
- **cbench-handler-actix-libb 1.0.0, `src/lib.rs` line 4:** `Sha256::digest` computes a SHA-256 hash. It is unreachable. This crate is a transitive dependency through cbench-handler-actix-liba.

No cryptography in the dependencies is reachable from the entry point.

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