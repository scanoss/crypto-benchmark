Two cryptographic uses sit in the dependency `cbench-deadfn-libb`, in `src/codec.rs`. The inventory tool returned no findings, so I read the source directly. I did not run a build or a call-graph tool.

- **Reachable:** `codec::sign` (lines 7–9) computes HMAC-SHA-256. The call path is `main` → `cbench_deadfn_liba::sign` → `cbench_deadfn_libb::codec::sign`.
- **Unreachable:** `codec::legacy_digest` (line 18) computes SHA-1. Nothing in `liba` or the app calls it.

`codec::checksum` is a plain XOR, so it is not cryptography. The `hmac`, `sha1` and `sha2` crates are listed as dependencies, but their sources are not in the project directory. I could not read them, so I report no uses inside them.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```