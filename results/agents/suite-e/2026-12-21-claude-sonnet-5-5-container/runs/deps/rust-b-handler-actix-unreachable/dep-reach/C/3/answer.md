The `fingerprint` handler is never registered. Only `/health` is routed, so `fingerprint` is dead code and nothing reaches libb's digest. The scanner's "unreachable" result holds for all six uses.

Six cryptographic uses appear in the dependencies, and none is reachable from the entry point. I read `app/src/main.rs`, `liba/src/lib.rs` and `libb/src/lib.rs` to check this. I did not read the actix-http sources, so the unreachable verdicts for the first five uses rest on the scanner's reachability data.

- **`cbench-handler-actix-libb`, `src/lib.rs:4` (SHA-256):** `main` registers only `/health`. The `fingerprint` handler in `main.rs` is marked `#[allow(dead_code)]` and is never routed. It is the only caller of `liba::fingerprint`, which calls `libb::digest`. The request to `/fingerprint?data=hello` therefore gets a 404. No path from `main` reaches the hash.
- **`actix-http` 3.20.0, `src/ws/proto.rs:238` (SHA-1):** This is the WebSocket handshake key hash. The app uses no WebSocket code, and the scanner reports it unreachable.
- **`actix-http` 3.20.0, `examples/tls_rustls.rs:46` and `:52`, and `examples/ws.rs:86` and `:92`:** These are `rcgen` self-signed certificate generation and `rustls` `ServerConfig` setup. They are example binaries of the dependency, not part of the application's call graph.

```json
{"claims": [
{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "actix-http", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "actix-http", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "actix-http", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "actix-http", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "actix-http", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```