The inventory lists 6 cryptographic uses in dependencies, and the scanner marks all 6 as unreachable from the application's entry point. I took each reachability value from the scanner's output and did not trace call paths myself.

**Unreachable**
- `actix-http` 3.20.0, `examples/tls_rustls.rs` line 46: `rcgen::generate_simple_self_signed` creates a self-signed certificate. It is example code.
- `actix-http` 3.20.0, `examples/tls_rustls.rs` line 52: `rustls::ServerConfig::builder` opens a TLS server config. It is example code.
- `actix-http` 3.20.0, `examples/ws.rs` line 86: `rcgen::generate_simple_self_signed` creates a self-signed certificate. It is example code.
- `actix-http` 3.20.0, `examples/ws.rs` line 92: `rustls::ServerConfig::builder` opens a TLS server config. It is example code.
- `actix-http` 3.20.0, `src/ws/proto.rs` line 238: `sha1::Sha1::new()` is a SHA-1 hash, used in the WebSocket handshake. The scanner finds no path to it from the entry point.
- `cbench-handler-actix-libb` 1.0.0, `src/lib.rs` line 4: `Sha256::digest` is a SHA-256 hash. The scanner finds no path to it from the entry point.

**Reachable**
- None.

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