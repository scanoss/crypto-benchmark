Findings 1 and 2 are the same call, so I report it once.

Two uses of cryptography exist in the dependencies, both in `cbench-deadfn-libb`, in `src/codec.rs`:
- **Reachable:** line 7 computes HMAC-SHA256 with `Hmac::<Sha256>::new_from_slice`. The call path is `main`, then `cbench_deadfn_liba.sign`, then `cbench_deadfn_libb::codec.sign`. I took this from the inventory's call chain and did not open the source myself.
- **Unreachable:** line 18 computes a SHA-1 digest with `sha1::Sha1::digest`. The inventory found no call path to it from the entry point.

```json
{"claims": [
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [7, 7], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```