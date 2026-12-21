All six findings that the inventory lists are marked unreachable. I took that status from the scanner's output and did not check it against the source. The scanner lists no other cryptographic uses in the dependencies.

**actix-http 3.20.0** (pulled in through actix-web):
- `examples/tls_rustls.rs:46` generates a self-signed certificate with rcgen. It sits in an example program and is unreachable.
- `examples/tls_rustls.rs:52` builds a rustls `ServerConfig` and is unreachable.
- `examples/ws.rs:86` generates a self-signed certificate with rcgen. It is also in an example and is unreachable.
- `examples/ws.rs:92` builds a rustls `ServerConfig` and is unreachable.
- `src/ws/proto.rs:238` creates a SHA-1 hasher, `sha1::Sha1::new()`. It is unreachable.

**cbench-handler-actix-libb 1.0.0** (pulled in through cbench-handler-actix-liba):
- `src/lib.rs:4` computes a SHA-256 digest with `Sha256::digest`. It is unreachable.

The scanner reports no reachable cryptographic use in any dependency.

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