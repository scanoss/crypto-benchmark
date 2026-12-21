The inventory has three findings, all in `cbench-deadfn-libb` 1.0.0. The application reaches it through `cbench-deadfn-liba`. Two findings are the same HMAC-SHA256 call, reported twice, so I list it as one use. The SHA-1 call is never reached.

- **Reachable:** HMAC-SHA256 at `src/codec.rs` line 7. The call chain is `cbench_deadfn_liba.sign`, then `cbench_deadfn_libb::codec.sign`, then `Hmac::<Sha256>::new_from_slice`. The entry kind is `main`.
- **Unreachable:** SHA-1 at `src/codec.rs` line 18 (`sha1::Sha1::digest`). No call path from the entry point runs it. It is also a weak hash, but it is dead code here.

None of the three findings is post-quantum relevant (all are marked not applicable). They are a MAC and a hash, not public-key cryptography.

```json
{"claims": [
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [7, 7], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```