The inventory has three findings. All three are in `src/codec.rs` of `cbench-deadfn-libb@1.0.0`, which the application reaches through `cbench-deadfn-liba`. The scanner marks all three unreachable. I didn't check the call paths beyond the scanner's reachability field.

- **HMAC-SHA256, line 7:** `Hmac::<Sha256>::new_from_slice(KEY)` creates the MAC. The scanner reported it twice (findings 1 and 2, with slightly different algorithm labels), but it is one call, so I report it once.
- **SHA-1, line 18:** `sha1::Sha1::digest(data)` computes a hash.

No dependency cryptography is marked reachable from the entry point.

```json
{"claims": [
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [7, 7], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```