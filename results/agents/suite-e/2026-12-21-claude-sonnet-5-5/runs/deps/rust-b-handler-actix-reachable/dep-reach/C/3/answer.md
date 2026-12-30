The scanner found six cryptographic uses in dependencies. One is reachable from the application's entry point and five are not. I relied on the scanner's reachability results and did not check the source files myself.

**Reachable**
- `cbench-handler-actix-libb` 1.0.0, `src/lib.rs` line 4: SHA-256 via `Sha256::digest`. The call chain is `cbench_handler_actix_liba.fingerprint` → `cbench_handler_actix_libb.digest`.

**Unreachable** (all in `actix-http` 3.20.0)
- `examples/tls_rustls.rs` line 46: `rcgen::generate_simple_self_signed` creates a self-signed certificate. It is in an example, which the application never runs.
- `examples/tls_rustls.rs` line 52: `rustls::ServerConfig::builder` opens a TLS configuration. Also in an example.
- `examples/ws.rs` line 86: `rcgen::generate_simple_self_signed`. Also in an example.
- `examples/ws.rs` line 92: `rustls::ServerConfig::builder`. Also in an example.
- `src/ws/proto.rs` line 238: SHA-1 via `sha1::Sha1::new`, in the WebSocket handshake code. The scanner found no call path to it from the entry point.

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