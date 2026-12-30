Two findings point at the same HMAC call, so I'm reporting it once.

**Reachable:** `src/codec.rs` line 7 in `cbench-deadfn-libb@1.0.0` computes HMAC-SHA256. The call path is main → `cbench_deadfn_liba.sign` → `cbench_deadfn_libb::codec.sign`, which reaches `Hmac::<Sha256>::new_from_slice`.

**Unreachable:** `src/codec.rs` line 18 in `cbench-deadfn-libb@1.0.0` computes a SHA-1 digest. No call path from the entry point reaches it.

I relied on the scanner's reachability results and did not read the source files myself.

```json
{"claims": [
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [7, 7], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```