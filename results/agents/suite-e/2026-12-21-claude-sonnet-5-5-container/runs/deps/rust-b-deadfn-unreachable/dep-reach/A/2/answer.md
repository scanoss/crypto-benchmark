The application's entry point reaches none of the cryptography in its dependencies. `main` calls only `cbench_deadfn_liba::checksum`. That function goes to `libb::codec::checksum`, which is a plain XOR fold with no crypto.

The two cryptographic uses are both in `cbench-deadfn-libb`, in `src/codec.rs`:
- **HMAC-SHA256, lines 7–9:** `sign` builds an `Hmac<Sha256>` with a hardcoded key, updates it and finalizes it. Nothing reachable from `main` calls it. `liba::sign` forwards to it, but `main` never calls `liba::sign`.
- **SHA-1, line 18:** `legacy_digest` calls `Sha1::digest`. Nothing calls it at all.

`liba` contains no cryptographic call of its own. I did not look at the source of the `hmac`, `sha1` and `sha2` crates. The internals of those crates would be unreachable here anyway, since the only calls into them are the two above.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```