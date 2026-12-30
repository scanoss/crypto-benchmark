The inventory lists six cryptographic uses in dependencies. One is reachable from the entry point and five are not.

**Reachable**
- `cbench-handler-actix-libb` (`src/lib.rs`, line 4) computes SHA-256 with `Sha256::digest`. The call path is `cbench_handler_actix_liba.fingerprint` → `cbench_handler_actix_libb.digest`.

**Unreachable**
- `actix-http` 3.20.0, `src/ws/proto.rs`, line 238: SHA-1 hashing with `sha1::Sha1::new()`. No call path from the entry point reaches it.
- `actix-http`, `examples/tls_rustls.rs`, line 46: `rcgen::generate_simple_self_signed`, which creates a self-signed certificate. It sits in example code.
- `actix-http`, `examples/tls_rustls.rs`, line 52: `rustls::ServerConfig::builder()`, which opens a TLS server configuration. It sits in example code.
- `actix-http`, `examples/ws.rs`, line 86: `rcgen::generate_simple_self_signed`, in example code.
- `actix-http`, `examples/ws.rs`, line 92: `rustls::ServerConfig::builder()`, in example code.

I took the reachability verdicts from the scanner's output and did not check them independently.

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