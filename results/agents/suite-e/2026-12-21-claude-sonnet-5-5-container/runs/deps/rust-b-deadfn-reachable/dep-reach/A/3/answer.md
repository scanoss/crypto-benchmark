The registry crates (hmac, sha2, sha1) aren't installed here, so I could only inspect the path dependencies `cbench-deadfn-liba` and `cbench-deadfn-libb`. Both are in the project tree. I can't report any use inside the registry crates' own source, because I haven't seen it.

**Reachable.** `main` calls `liba::sign`. That calls `libb::codec::sign`, which does the following:
- It builds `Hmac::<Sha256>::new_from_slice` (HMAC-SHA-256) at `libb/src/codec.rs` line 6. This creates the MAC.
- It calls `mac.finalize()` at line 8. The HMAC runs here, with SHA-256 as the underlying hash.

I report these as a single HMAC-SHA-256 use at lines 6–8.

**Unreachable.** `legacy_digest` in `libb/src/codec.rs` (line 18) computes SHA-1. Nothing calls it, and `liba` doesn't re-export it. `checksum` is an XOR, not cryptography. It isn't reachable from `main` either.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [6, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```