The inventory lists six cryptographic uses in dependencies. Only one is reachable from the application's entry point. I took the reachability verdicts from the scanner's inventory and didn't check them against the source.

**Reachable**
- `cbench-handler-actix-libb`, `src/lib.rs` line 4: SHA-256 hash. The call chain is `liba.fingerprint` → `libb.digest` → `Sha256::digest`.

**Unreachable**
- `actix-http` 3.20.0, `examples/tls_rustls.rs` line 46: `rcgen::generate_simple_self_signed`, a self-signed certificate. This is example code.
- `actix-http` 3.20.0, `examples/tls_rustls.rs` line 52: `rustls::ServerConfig::builder`, a TLS context. This is example code.
- `actix-http` 3.20.0, `examples/ws.rs` line 86: `rcgen::generate_simple_self_signed`, a self-signed certificate. This is example code.
- `actix-http` 3.20.0, `examples/ws.rs` line 92: `rustls::ServerConfig::builder`, a TLS context. This is example code.
- `actix-http` 3.20.0, `src/ws/proto.rs` line 238: SHA-1 hash, used for the WebSocket handshake. The scanner found no call path from the entry point to it.

```json
{"claims": [
{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "actix-http", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "actix-http", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "actix-http", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "actix-http", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "actix-http", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```