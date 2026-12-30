Neither of the two cryptographic uses in the dependencies is reachable from the application's entry point. The scanner inventory came back empty, so I read the source directly.

The call chain is `main` → `cbench_deadfn_liba::checksum` → `cbench_deadfn_libb::codec::checksum`. That function is a plain XOR fold and does no cryptography.

Both cryptographic uses are in `libb/src/codec.rs`, in the `cbench-deadfn-libb` dependency:
- **HMAC-SHA256 in `sign` (lines 7–9):** `liba::sign` wraps it, but nothing in `main` calls either one, so it is unreachable.
- **SHA-1 in `legacy_digest` (line 18):** nothing calls it, so it is unreachable.

`libb` also lists `sha1` and `sha2` as dependencies. The only calls into them are the two above.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```