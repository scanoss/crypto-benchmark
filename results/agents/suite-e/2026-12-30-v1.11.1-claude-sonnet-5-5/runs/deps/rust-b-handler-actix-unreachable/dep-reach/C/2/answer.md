No call path from the application's `main` reaches any of the five cryptographic uses the scanner found. All five sit in `actix-http` 3.20.0, which comes in through `actix-web` 4.18.1.

I searched the application's own code for websocket handshake or `ws::` usage and found only `fn main` in `app/src/main.rs`. I did not trace the call graph further myself. The "unreachable" verdicts rest on the scanner's reachability result plus that search.

- **`examples/tls_rustls.rs` line 46 and `examples/ws.rs` line 86:** these call `rcgen::generate_simple_self_signed` to make a self-signed certificate. They are example programs, so the application never runs them.
- **`examples/tls_rustls.rs` line 52 and `examples/ws.rs` line 92:** these call `rustls::ServerConfig::builder` to open a TLS server configuration. They are also example programs.
- **`src/ws/proto.rs` line 238:** this creates a SHA-1 hasher, which `actix-http` uses to compute the websocket handshake accept key. The application's code never calls the websocket handshake, so this is unreachable too.

```json
{"claims": [
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```