Only the application's `main` is an entry point, and it reaches no cryptography. It calls `liba::checksum`, which calls `libb::codec::checksum`, and that is a plain XOR fold. The two cryptographic uses I found are both in `cbench-deadfn-libb`, in `src/codec.rs`, and neither is reachable:

- **`codec::sign`, lines 23–25** (HMAC-SHA256): `liba::sign` wraps it, but nothing in `main` calls either function.
- **`codec::legacy_digest`, line 34** (SHA-1): nothing calls it at all.

The `hmac`, `sha1` and `sha2` crates are in the dependency tree, but I only checked the project's own crates (`app`, `liba` and `libb`). I didn't look inside the third-party crates, because their source isn't in the project directory and I had no network access. The claims below cover only the calls in `libb`.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [23, 25], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [34, 34], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```