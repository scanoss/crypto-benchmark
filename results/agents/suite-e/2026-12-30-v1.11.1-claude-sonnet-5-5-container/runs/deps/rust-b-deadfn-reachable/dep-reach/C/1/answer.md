Only one dependency, `cbench-deadfn-libb`, contains cryptographic calls. It is reached through `cbench-deadfn-liba`. The inventory tool returned no findings, so I read the source directly. The `hmac`, `sha1` and `sha2` crates were not available offline, so I did not examine their internals.

- **Reachable:** `main` calls `liba::sign`, which calls `libb::codec::sign`. That function computes HMAC-SHA256 with a hardcoded key (`codec.rs` lines 7–9: `new_from_slice`, `update`, `finalize`).
- **Unreachable:** `libb::codec::legacy_digest` computes a SHA-1 digest (`codec.rs` line 18). Nothing calls it, so no path from `main` reaches it.
- **Not cryptographic:** `checksum` is an XOR fold, so I left it out.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```