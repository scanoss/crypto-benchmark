I found five cryptographic uses in the dependencies. The scanner marks all five unreachable from the application's entry point, so I found no reachable cryptography in the dependencies. I took the reachability values from the inventory and did not check the call paths myself.

All five are in `actix-http` 3.20.0, which comes in through `actix-web` 4.18.1:
- **Example files:** `examples/tls_rustls.rs` (lines 46 and 52) and `examples/ws.rs` (lines 86 and 92). Each file generates a self-signed certificate with `rcgen` and opens a `rustls` server configuration. Examples are separate programs, not part of the application's call graph.
- **WebSocket hash:** `src/ws/proto.rs` line 238 creates a SHA-1 hasher. The scanner shows no call path to it from the entry point.

```json
{"claims": [
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```