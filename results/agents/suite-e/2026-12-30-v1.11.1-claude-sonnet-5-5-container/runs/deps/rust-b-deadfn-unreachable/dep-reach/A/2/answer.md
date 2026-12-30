The entry point is `main`. It calls only `liba::checksum`, which calls `libb::codec::checksum`. That function is an XOR fold, so it isn't cryptographic. The registry sources for `hmac`, `sha1` and `sha2` aren't available offline. That means I could only look at the calls in the two path dependencies, `liba` and `libb`.

Both cryptographic uses are in `libb/src/codec.rs`, and neither is reachable from `main`:
- **`sign` (lines 22–24)** computes HMAC-SHA-256. It builds the MAC with `Hmac::<Sha256>::new_from_slice`, then calls `update` and `finalize`. Only `liba::sign` calls it, and `main` never calls that.
- **`legacy_digest` (line 33)** computes SHA-1 with `sha1::Sha1::digest`. Nothing calls it.

The HMAC use is one call chain, so I reported it as one claim covering lines 22–24. The SHA-256 hash inside it is part of that same call, so I didn't report it separately.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [22, 24], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [33, 33], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```