The application never reaches any of the cryptography in its dependencies. `main` (`app/src/main.rs:7`) calls only `cbench_deadfn_liba::checksum`. That function calls `cbench_deadfn_libb::codec::checksum`, which is a plain XOR fold and not cryptographic.

The inventory lists three uses, all in `cbench-deadfn-libb` (`libb/src/codec.rs`). Nothing on the path from `main` calls `codec::sign` or `codec::legacy_digest`, so I marked all three unreachable:

- **HMAC-SHA256, lines 7–9:** `codec::sign` builds the MAC with `Hmac::<Sha256>::new_from_slice(KEY)`. Only `liba::sign` calls it, and the application never calls that.
- **SHA-1, line 18:** `codec::legacy_digest` calls `sha1::Sha1::digest`. Nothing in the project calls it.

The scanner reported the HMAC call twice, as ids 1 and 2, with the same file and line. I report it once, at the lines of the full call.

```json
{"claims": [
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```