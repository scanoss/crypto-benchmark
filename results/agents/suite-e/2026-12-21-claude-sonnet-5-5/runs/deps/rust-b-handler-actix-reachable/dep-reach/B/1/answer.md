The inventory lists six cryptographic uses in dependencies. The application reaches one of them and never calls the other five.

**Reachable**
- `cbench-handler-actix-libb` 1.0.0, `src/lib.rs` line 4: a SHA-256 hash, `Sha256::digest(data)`. The call chain is `cbench_handler_actix_liba.fingerprint` → `cbench_handler_actix_libb.digest`.

**Unreachable**
- `actix-http` 3.20.0, `examples/tls_rustls.rs` line 46: `rcgen::generate_simple_self_signed` creates a self-signed certificate. It sits in an example program.
- `actix-http` 3.20.0, `examples/tls_rustls.rs` line 52: `rustls::ServerConfig::builder` opens a TLS server configuration. It is in the same example.
- `actix-http` 3.20.0, `examples/ws.rs` line 86: `rcgen::generate_simple_self_signed` creates a self-signed certificate. It sits in an example program.
- `actix-http` 3.20.0, `examples/ws.rs` line 92: `rustls::ServerConfig::builder` opens a TLS server configuration. It is in the same example.
- `actix-http` 3.20.0, `src/ws/proto.rs` line 238: a SHA-1 hash, `sha1::Sha1::new()`. This is the WebSocket handshake accept-key hash. The scanner found no call path to it from the application's entry point.

I did not read the source files myself. The verdicts come from the scanner's reachability results.

```json
{"claims": [
{"component": "pkg:cargo/cbench-handler-actix-libb@1.0.0", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```