Neither of the two cryptographic uses in the dependencies is reachable from the entry point.

`main` in `app/src/main.rs` calls only `cbench_deadfn_liba::checksum`. That function calls `libb::codec::checksum`, which is a plain XOR fold and not cryptography.

The two cryptographic uses are both in `cbench-deadfn-libb`, file `src/codec.rs`:
- **Lines 7–9, HMAC-SHA256:** `codec::sign` builds an HMAC over SHA-256. `liba::sign` wraps it, but nothing calls `liba::sign`, so it is unreachable.
- **Line 18, SHA-1:** `codec::legacy_digest` hashes with SHA-1. Nothing calls it, so it is unreachable.

I read only the project's own crates (`app`, `liba`, `libb`). I did not read the source of the third-party crates `hmac`, `sha2` and `sha1`, so I list no uses inside them. A shell command was also denied, so I used file reads and globbing only.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```