The inventory lists five cryptographic uses in dependencies. All five are in `actix-http` 3.20.0, which is pulled in by `actix-web` 4.18.1. The scanner marks every one as unreachable from the application's entry point, so none of the dependency cryptography is reached. I took the reachability from the scanner's report and did not trace the call paths myself.

Three of the five are in example programs (`examples/tls_rustls.rs` and `examples/ws.rs`). Examples are separate binaries that the application's entry point doesn't run.

The fifth is the SHA-1 hash in `src/ws/proto.rs`. It is probably the WebSocket handshake accept-key computation, which uses SHA-1. The scanner found no path from the entry point to it. I haven't confirmed what the function does.

```json
{"claims": [
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```