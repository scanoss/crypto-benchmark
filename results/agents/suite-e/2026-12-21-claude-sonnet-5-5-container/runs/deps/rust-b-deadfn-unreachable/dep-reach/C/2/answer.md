The application's entry point reaches none of the cryptography in its dependencies. `main` calls only `liba::checksum`, which calls `libb::codec::checksum`. That function is a plain XOR fold and performs no cryptographic operation.

The scanner found three uses, all in `libb` (`cbench-deadfn-libb`, `src/codec.rs`). I read the source to confirm that no call path reaches any of them:

- **HMAC-SHA256, line 7:** `Hmac::<Sha256>::new_from_slice` sits inside `sign`. `liba::sign` wraps it, but nothing in `main` calls either one. The scanner listed this one twice, as ids 1 and 2, so I report it once.
- **SHA-1, line 18:** `sha1::Sha1::digest` sits inside `legacy_digest`. Nothing in the application or `liba` calls it.

```json
{"claims": [
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [7, 7], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```