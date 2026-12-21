The scanner found six cryptographic uses in dependencies. It marks one as reachable and five as unreachable. I did not check these against the source myself.

**Reachable**
- `cbench-handler-actix-libb` 1.0.0, `src/lib.rs:4`: SHA-256 digest through `Sha256::digest`. The scanner traces a path to it from `cbench_handler_actix_liba.fingerprint`.

**Unreachable**
- `actix-http` 3.20.0, `examples/tls_rustls.rs:46`: `rcgen::generate_simple_self_signed`, which makes a self-signed certificate. It sits in an example program.
- `actix-http` 3.20.0, `examples/tls_rustls.rs:52`: `rustls::ServerConfig::builder`, which sets up a TLS server context. It is in the same example.
- `actix-http` 3.20.0, `examples/ws.rs:86`: `rcgen::generate_simple_self_signed`. It sits in an example program.
- `actix-http` 3.20.0, `examples/ws.rs:92`: `rustls::ServerConfig::builder`. It is in the same example.
- `actix-http` 3.20.0, `src/ws/proto.rs:238`: SHA-1 through `sha1::Sha1::new`. This is the WebSocket handshake hash. The scanner found no call path to it from the application's entry point.

The two `rustls` findings are TLS setup calls, not a specific algorithm, so I recorded the algorithm as "unknown". For the `rcgen` certificate findings I put the algorithm as "unknown" too, because the call does not fix one.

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