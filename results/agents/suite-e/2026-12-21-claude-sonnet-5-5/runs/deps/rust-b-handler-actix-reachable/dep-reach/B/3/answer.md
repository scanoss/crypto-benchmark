The inventory lists six cryptographic uses in dependencies. One is reachable from the entry point and five are not. I took the reachability verdicts from the scanner's output and did not check them independently.

**Reachable**
- `cbench-handler-actix-libb`, `src/lib.rs` line 4: SHA-256 digest. The call path is `cbench_handler_actix_liba.fingerprint` → `cbench_handler_actix_libb.digest`.

**Unreachable**
- `actix-http` 3.20.0, `src/ws/proto.rs` line 238: SHA-1 hasher, `sha1::Sha1::new()`. The scanner found no call path to it from the entry point.
- `actix-http` 3.20.0, `examples/tls_rustls.rs` line 46: `rcgen::generate_simple_self_signed`, which generates a self-signed certificate. It is example code.
- `actix-http` 3.20.0, `examples/tls_rustls.rs` line 52: `rustls::ServerConfig::builder()`, which opens a TLS server configuration. It is example code.
- `actix-http` 3.20.0, `examples/ws.rs` line 86: `rcgen::generate_simple_self_signed`, example code.
- `actix-http` 3.20.0, `examples/ws.rs` line 92: `rustls::ServerConfig::builder()`, example code.

The four example findings have no algorithm attached, so I recorded them as "unknown".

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