Nothing in the dependencies' cryptography is reachable from the entry point. The scanner inventory came back empty, so I read the source directly.

The entry point is `main` in `app/src/main.rs`. It calls only `cbench_deadfn_liba::checksum`, which calls `cbench_deadfn_libb::codec::checksum`. That function is a plain XOR fold, not cryptography.

The only cryptographic uses in the dependencies are in `libb/src/codec.rs`:
- **`sign` (lines 23–25):** it computes HMAC-SHA-256 with a hardcoded key. `liba::sign` wraps it, but nothing calls `liba::sign` from `main`, so it is unreachable.
- **`legacy_digest` (line 34):** it computes a SHA-1 digest. Nothing calls it at all, so it is unreachable.

I reported the HMAC-SHA-256 call as one HMAC claim, not a separate SHA-256 claim. The `hmac`, `sha1` and `sha2` crates are declared in `libb/Cargo.toml`, but their sources aren't vendored here. This is an offline setup, so I couldn't inspect them. I haven't reported any use inside those crates.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [23, 25], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [34, 34], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```