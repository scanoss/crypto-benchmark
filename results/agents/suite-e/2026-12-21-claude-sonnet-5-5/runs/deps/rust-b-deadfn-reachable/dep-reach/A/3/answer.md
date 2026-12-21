The application reaches one cryptographic use in its dependencies, and one other use is never called. I read the source in the project directory. I didn't read the registry crates (`hmac`, `sha2`, `sha1`) themselves, because their sources weren't in the project tree. So I report only the calls made from `libb`.

**Call path:** `app/src/main.rs` `main` calls `cbench_deadfn_liba::sign`. That calls `cbench_deadfn_libb::codec::sign`, which computes the HMAC.

- **Reachable:** `libb/src/codec.rs` lines 7–9 build an HMAC-SHA256 with a hard-coded key and compute the MAC. I report this as one HMAC use, not a separate SHA-256 use.
- **Unreachable:** `libb/src/codec.rs` line 18, `legacy_digest`, computes a SHA-1 digest. Nothing calls it, from `liba` or from the application.
- **Not cryptography:** `checksum` is an XOR fold, so I didn't report it.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "libb/src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "libb/src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```