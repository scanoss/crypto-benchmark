Nothing in this application's dependencies is cryptographic apart from `libb`. The inventory scan returned no findings, so I read the source directly. The dependency chain is app → `liba` → `libb`, and `libb` pulls in the `hmac`, `sha1` and `sha2` crates. I did not open the source of those crates.

- **Reachable:** `main` calls `liba::sign`, which calls `libb::codec::sign`. That function computes HMAC-SHA-256 over the input. The call is in `codec.rs` lines 7–9. It creates the HMAC with SHA-256 as its hash, feeds in the data, and finalizes it. I report it as one HMAC claim and one SHA-256 claim.
- **Unreachable:** `libb::codec::legacy_digest` computes a SHA-1 hash at line 18. Nothing calls it. `liba` doesn't re-export it, and `main` calls only `sign`.
- **Not cryptographic:** `checksum` is an XOR fold, so it is not a cryptographic use.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 7], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```