Of the six cryptographic uses the scanner found in dependencies, one is reachable from the application's entry point and five are not. I relied on the scanner's reachability results and did not open the source files myself.

**Reachable**
- `cbench-handler-actix-libb` 1.0.0, `src/lib.rs` line 4: a SHA-256 hash (`Sha256::digest`). The call path is `cbench_handler_actix_liba.fingerprint`, then `cbench_handler_actix_libb.digest`.

**Unreachable**
- `actix-http` 3.20.0, `examples/tls_rustls.rs` line 46: `rcgen::generate_simple_self_signed` creates a self-signed certificate. It is in an example, not on any path from the entry point.
- `actix-http` 3.20.0, `examples/tls_rustls.rs` line 52: `rustls::ServerConfig::builder` opens a TLS configuration.
- `actix-http` 3.20.0, `examples/ws.rs` line 86: another `rcgen::generate_simple_self_signed` call that creates a certificate.
- `actix-http` 3.20.0, `examples/ws.rs` line 92: another `rustls::ServerConfig::builder` call.
- `actix-http` 3.20.0, `src/ws/proto.rs` line 238: `sha1::Sha1::new` starts a SHA-1 hash, used for the WebSocket handshake. The scanner found no call path to it from the entry point.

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