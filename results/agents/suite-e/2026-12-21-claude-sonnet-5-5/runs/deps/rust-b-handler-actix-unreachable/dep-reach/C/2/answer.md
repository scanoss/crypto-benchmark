I'm relying on the scanner's reachability results. I tried to check them against the source, but the shell was denied.

The inventory has 6 cryptographic uses in dependencies, and the scanner marks all 6 unreachable from the application's entry point. None is reachable.

- **actix-http 3.20.0, `examples/tls_rustls.rs` line 46:** `rcgen::generate_simple_self_signed` generates a self-signed certificate. It is in an example, not library code.
- **actix-http 3.20.0, `examples/tls_rustls.rs` line 52:** `rustls::ServerConfig::builder` opens a TLS server configuration. It is in the same example.
- **actix-http 3.20.0, `examples/ws.rs` line 86:** `rcgen::generate_simple_self_signed` generates a self-signed certificate. It is in an example.
- **actix-http 3.20.0, `examples/ws.rs` line 92:** `rustls::ServerConfig::builder` opens a TLS server configuration. It is in the same example.
- **actix-http 3.20.0, `src/ws/proto.rs` line 238:** `sha1::Sha1::new` computes a SHA-1 hash. This is the WebSocket handshake hash, and the scanner found no call path to it.
- **cbench-handler-actix-libb 1.0.0, `src/lib.rs` line 4:** `Sha256::digest(data)` computes a SHA-256 hash. The scanner found no call path from the entry point to it.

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