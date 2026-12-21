No cryptography in the dependencies is reachable from the entry point. Two uses exist, and both are unreachable.

`main` calls only `cbench_deadfn_liba::checksum`. That function calls `libb::codec::checksum`, which is a plain XOR fold and not cryptographic. The only cryptographic code sits in `libb/src/codec.rs`:

- **HMAC-SHA-256, lines 7–9:** `sign` builds an `Hmac<Sha256>` from a hard-coded key and computes the MAC. `liba::sign` wraps it, but nothing calls `liba::sign` from `main`, so the path never starts at the entry point.
- **SHA-1, line 18:** `legacy_digest` hashes with `sha1::Sha1::digest`. Nothing in the project calls it.

I could not read the source of the `hmac`, `sha2` and `sha1` crates themselves. They are not in the project directory, so I did not report uses inside them.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```