Two of the three findings are the same call reported twice, so they make one use. I haven't opened the source myself. This answer rests on the scanner's inventory.

- **HMAC-SHA256, `src/codec.rs` line 7 (reachable):** The call is `Hmac::<Sha256>::new_from_slice(KEY)` in `cbench-deadfn-libb`. The scanner traces a path from `main` through `cbench_deadfn_liba.sign` and `cbench_deadfn_libb::codec.sign` to this call.
- **SHA-1, `src/codec.rs` line 18 (unreachable):** The call is `sha1::Sha1::digest(data)` in `cbench-deadfn-libb`. The scanner found no call path to it from the entry point.

```json
{"claims": [
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [7, 7], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```