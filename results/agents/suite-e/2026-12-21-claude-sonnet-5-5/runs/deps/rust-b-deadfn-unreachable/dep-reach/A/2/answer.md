Only one path from `main` reaches a dependency, and it runs no cryptography. The app's `main` calls `cbench_deadfn_liba::checksum`, which calls `libb::codec::checksum`. That function is a plain XOR fold, not a cryptographic operation.

The two cryptographic uses are both in `cbench-deadfn-libb`, in `src/codec.rs`. Neither is reachable:

- **HMAC-SHA256, lines 7–9, unreachable.** This is `codec::sign`, which builds the HMAC, updates it and finalizes it. `liba::sign` wraps it, but nothing in `main` calls either one.
- **SHA-1, line 18, unreachable.** This is `codec::legacy_digest`, and nothing calls it at all.

I could only read the workspace sources. The `hmac`, `sha2` and `sha1` crates aren't vendored here, so I couldn't inspect their internals. I report only the call sites in `libb`. I couldn't run any commands in this environment, so this is from reading the files directly.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```