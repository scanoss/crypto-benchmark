I found five cryptographic uses in the dependencies, all in `actix-http` 3.20.0. The scanner marks all five unreachable from the entry point. A search of the project's `.rs` files for `ws::`, `hash_key` and `actix-web-actors` found no websocket code, which fits the scanner's result for the SHA-1 use. I did not trace call paths myself, so the other four rest on the scanner's result alone.

- **Example programs:** `examples/tls_rustls.rs` and `examples/ws.rs` each build a self-signed certificate with `rcgen` (lines 46 and 86) and a rustls `ServerConfig` (lines 52 and 92). Examples are separate binaries, not part of the application's call graph.
- **SHA-1:** `src/ws/proto.rs` line 238 creates a `sha1::Sha1` hasher for the websocket handshake. The application never calls the websocket code.

```json
{"claims": [
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```