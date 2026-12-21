The inventory lists six cryptographic uses in dependencies. Only one is reachable from the entry point. I did not check the scanner's reachability results against the source myself.

**Reachable**
- `cbench-handler-actix-libb` 1.0.0, `src/lib.rs` line 4, SHA-256 hash. The call chain is `cbench_handler_actix_liba.fingerprint`, then `cbench_handler_actix_libb.digest`, then `Sha256::digest`. The scanner marks the entry as a framework entry.

**Unreachable**
- `actix-http` 3.20.0, `examples/tls_rustls.rs`:
  - Line 46: `rcgen::generate_simple_self_signed` generates a self-signed certificate.
  - Line 52: `rustls::ServerConfig::builder` opens a TLS context.
- `actix-http` 3.20.0, `examples/ws.rs`:
  - Line 86: `rcgen::generate_simple_self_signed` generates a self-signed certificate.
  - Line 92: `rustls::ServerConfig::builder` opens a TLS context.
- `actix-http` 3.20.0, `src/ws/proto.rs` line 238: a SHA-1 hash, which is the WebSocket handshake accept key. The scanner marks it unreachable.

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