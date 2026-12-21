Two of the three findings are the same call, so I report it once. Both entries point at `src/codec.rs` line 7. I didn't open the source myself, so this relies on the scanner's reachability data.

- **HMAC-SHA256, `src/codec.rs` line 7: reachable.** It is in `cbench-deadfn-libb`, and the scanner traces a call path from `main` through `cbench_deadfn_liba.sign` and `cbench_deadfn_libb::codec.sign`.
- **SHA-1, `src/codec.rs` line 18: unreachable.** It is a `sha1::Sha1::digest` call in the same crate, and the scanner found no call path to it from the entry point.

```json
{"claims": [
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [7, 7], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```