Only the first-party crates are present on disk. The registry sources for `hmac`, `sha1` and `sha2` are not, so I could not inspect their internals. The `cbench-deadfn-libb` crate has two cryptographic uses, both in `src/codec.rs`.

- **Reachable:** `main` calls `cbench_deadfn_liba::sign`. That calls `cbench_deadfn_libb::codec::sign`, which builds an HMAC-SHA256 with `Hmac::<Sha256>::new_from_slice`, then `update` and `finalize` (lines 22-24). I report this as one HMAC-SHA256 use at lines 22-24.
- **Unreachable:** `legacy_digest` (line 33) computes SHA-1 with `sha1::Sha1::digest`. Nothing in the application or in `liba` calls it. `liba` calls only `sign` and `checksum`.
- **Not cryptographic:** `checksum` is a plain XOR fold, so I did not report it.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [22, 24], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [33, 33], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```