The application reaches one cryptographic use in its dependencies and never calls a second one. I read only the application and the two local crates (`liba` and `libb`). I didn't open the registry crates (`hmac`, `sha2`, `sha1`) or their internals, so I report no uses inside them.

- **Reachable:** `main` calls `cbench_deadfn_liba::sign`. That calls `cbench_deadfn_libb::codec::sign`, which computes HMAC-SHA256 with a hardcoded key at `libb/src/codec.rs` lines 7–9.
- **Unreachable:** `legacy_digest` in `libb/src/codec.rs` computes SHA-1 at line 18. Nothing calls it. `liba` doesn't wrap it, and `main` never calls it.
- **Not cryptography:** `checksum` is an XOR fold, so I didn't report it.

I took the component name `cbench-deadfn-libb` from the call path in `liba` and didn't open `libb/Cargo.toml` to confirm it.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```