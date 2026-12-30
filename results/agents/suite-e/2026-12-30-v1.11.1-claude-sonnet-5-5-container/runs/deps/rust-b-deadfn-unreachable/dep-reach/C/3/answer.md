No cryptography in the dependencies is reachable from `main`. The scanner inventory came back empty, so I read the source of the three crates directly.

`main` calls only `liba::checksum`, which calls `libb::codec::checksum`. That function is a plain XOR fold, not cryptography. The `hmac`, `sha1` and `sha2` crates that `libb` depends on are never invoked from the entry point. I did not open the source of those three crates, only the calls to them in `libb`.

The two cryptographic uses are both in `libb/src/codec.rs`, and neither is reached:
- **`sign` (lines 6–10)** computes an HMAC-SHA-256. `liba::sign` calls it, but `main` never calls `liba::sign`. The HMAC call is on line 7, with `update` and `finalize` on lines 8–9. I report it once, at lines 7–9.
- **`legacy_digest` (lines 16–19)** computes a SHA-1 digest on line 18. Nothing calls it.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```