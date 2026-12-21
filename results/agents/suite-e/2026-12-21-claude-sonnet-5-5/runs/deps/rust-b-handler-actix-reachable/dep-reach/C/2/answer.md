The inventory lists six cryptographic uses in dependencies. Only one is reachable from the entry point. I relied on the scanner's reachability results and didn't open the source files myself.

**Reachable**
- `cbench-handler-actix-libb` 1.0.0, `src/lib.rs` line 4, SHA-256 (`Sha256::digest`). The call chain is `cbench_handler_actix_liba.fingerprint`, then `cbench_handler_actix_libb.digest`.

**Unreachable**
- `actix-http` 3.20.0, `src/ws/proto.rs` line 238, SHA-1 (`sha1::Sha1::new`). The scanner found no path to it.
- `actix-http` 3.20.0, `examples/tls_rustls.rs` line 46, self-signed certificate generation with `rcgen`. This is example code.
- `actix-http` 3.20.0, `examples/tls_rustls.rs` line 52, `rustls::ServerConfig::builder` (TLS context). This is example code.
- `actix-http` 3.20.0, `examples/ws.rs` line 86, self-signed certificate generation with `rcgen`. This is example code.
- `actix-http` 3.20.0, `examples/ws.rs` line 92, `rustls::ServerConfig::builder` (TLS context). This is example code.

```json
{"claims": [
{"component": "pkg:cargo/cbench-handler-actix-libb@1.0.0", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```