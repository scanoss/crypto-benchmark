I found five cryptographic uses in the dependencies. All five are in `actix-http` 3.20.0, which `actix-web` 4.18.1 pulls in. The scanner marks every one as unreachable from the application's entry point, so the application never calls any dependency cryptography. I took the reachability from the scanner's own flag and did not trace call paths myself.

**Unreachable**
- `examples/tls_rustls.rs`, line 46: `rcgen::generate_simple_self_signed` generates a self-signed certificate. This is example code.
- `examples/tls_rustls.rs`, line 52: `rustls::ServerConfig::builder` opens a TLS server configuration. This is example code.
- `examples/ws.rs`, line 86: `rcgen::generate_simple_self_signed` generates a self-signed certificate. This is example code.
- `examples/ws.rs`, line 92: `rustls::ServerConfig::builder` opens a TLS server configuration. This is example code.
- `src/ws/proto.rs`, line 238: `sha1::Sha1::new()` creates a SHA-1 hasher. I'd expect this to be the WebSocket handshake accept-key computation, but I didn't open the file to confirm. The scanner still reports it as unreachable.

**Reachable**
- None.

The `algorithm` field is "unknown" for the `rcgen` and `rustls` calls because the call doesn't fix an algorithm.

```json
{"claims": [
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```