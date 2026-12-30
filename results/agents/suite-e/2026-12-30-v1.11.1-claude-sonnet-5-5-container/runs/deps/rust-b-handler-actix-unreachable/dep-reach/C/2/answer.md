The inventory scanner reports five cryptographic uses in the dependencies, all in `actix-http` 3.20.0, and it marks every one as unreachable. I did not trace call paths myself. The only check I ran was a search of the project's `.rs` files for websocket use (`ws::`, `websocket`, `actix_ws`, `handshake`), which found nothing. That is consistent with the SHA-1 call below being unreachable.

- **Examples:** `examples/tls_rustls.rs` (lines 46 and 52) and `examples/ws.rs` (lines 86 and 92) generate a self-signed certificate with `rcgen` and build a `rustls` server config. Cargo examples are separate binaries, so the application's entry point never runs them.
- **WebSocket handshake:** `src/ws/proto.rs` line 238 computes a SHA-1 hash for the handshake key. The application never uses the websocket module, so this call is not reached either.

No dependency cryptography is reachable from the application's entry point.

```json
{"claims": [
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [46, 46], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/tls_rustls.rs", "lines": [52, 52], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [86, 86], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "examples/ws.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:cargo/actix-http@3.20.0", "file": "src/ws/proto.rs", "lines": [238, 238], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```