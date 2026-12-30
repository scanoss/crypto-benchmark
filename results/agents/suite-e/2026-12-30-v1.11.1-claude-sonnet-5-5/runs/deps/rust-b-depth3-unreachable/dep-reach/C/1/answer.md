The application never reaches any dependency cryptography. The scanner inventory came back empty (0 findings), so I read the source directly.

- **Call chain:** `main` only prints "hello". It never calls `run`, which is the only function that calls `cbench_depth3_liba::seal`. That function leads to `cbench_depth3_libb::seal`, then `cbench_depth3_libc::mac`.
- **Cryptographic use:** `libc/src/lib.rs` lines 7–9 compute HMAC-SHA256 with the `hmac` and `sha2` crates. The calls are `Hmac::<Sha256>::new_from_slice`, `update` and `finalize`.
- **Verdict:** no call path from `main` runs it, so it is unreachable.
- **Not reported:** `liba` and `libb` only forward the call and do no cryptography themselves. The `hmac` and `sha2` crates' own sources are not in the project tree, so I report no uses inside them.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```