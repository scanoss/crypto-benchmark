Only the `cbench-deadfn-libb` crate's source is available. The registry crates (hmac, sha2, sha1) aren't installed, so I can't report uses inside them.

The entry point is `main` in `app/src/main.rs`. It calls `cbench_deadfn_liba::sign`, which calls `libb::codec::sign`.

- **Reachable:** `codec.rs` line 14 creates an HMAC-SHA-256 object with `Hmac::<Sha256>::new_from_slice`. Line 16 finalizes the MAC. Both are on the path from `main`. I report them as one HMAC-SHA-256 claim over lines 14–16, which includes the `update` call on line 15.
- **Unreachable:** `legacy_digest` in `codec.rs` (line 25) computes SHA-1. Nothing calls it, because `liba` only exposes `sign` and `checksum`.
- **Not cryptographic:** `checksum` is a plain XOR fold, so it isn't reported. It is also never called from `main`.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [14, 16], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [25, 25], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```