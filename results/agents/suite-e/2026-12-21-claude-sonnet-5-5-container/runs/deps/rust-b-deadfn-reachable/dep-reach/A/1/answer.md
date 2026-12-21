Two of the three cryptographic uses in the dependencies are reachable from `main`. The third is never called. The `hmac`, `sha1` and `sha2` sources aren't installed here: there is no cargo registry and the build is offline. I could only inspect the path crates `liba` and `libb`, so I report nothing from inside those three crates.

**Call path:** `main` calls `liba::sign`, which calls `libb::codec::sign`.

- **Reachable, HMAC:** `libb/src/codec.rs` line 14 creates an HMAC with a hard-coded key. Lines 15–16 feed in the data and finalize it. I report the whole call at lines 14–16.
- **Reachable, SHA-256:** the `Hmac::<Sha256>` type on line 14 fixes SHA-256 as the underlying hash, so I report it at the same call.
- **Unreachable, SHA-1:** `legacy_digest` at line 25 of `libb/src/codec.rs` calls `Sha1::digest`. Nothing calls this function.
- **Not cryptographic:** `checksum` is an XOR fold, so I don't report it.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [14, 16], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [14, 16], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [25, 25], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```