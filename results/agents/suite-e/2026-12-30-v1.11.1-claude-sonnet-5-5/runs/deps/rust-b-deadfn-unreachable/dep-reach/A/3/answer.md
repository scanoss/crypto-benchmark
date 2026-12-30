The only dependency source that makes cryptographic calls is `libb/src/codec.rs`, and I read all of it. I did not look at the sources of `hmac`, `sha2` or `sha1`, since the crates.io sources aren't in the project tree.

The entry point is `main`, which calls `liba::checksum`, which calls `libb::codec::checksum`. That function is only an XOR fold, so it is not cryptography.

- **HMAC-SHA-256 in `codec::sign` (lines 7–9): unreachable.** `liba::sign` calls it, but nothing in `main` calls `liba::sign`.
- **SHA-1 in `codec::legacy_digest` (line 18): unreachable.** Nothing calls this function.

```json
{"claims": [{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}, {"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}]}
```