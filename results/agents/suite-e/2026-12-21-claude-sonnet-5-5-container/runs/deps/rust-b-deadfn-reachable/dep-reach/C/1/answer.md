Findings 1 and 2 are the same call, so I report it once.

The inventory shows two cryptographic uses in the dependencies. Both are in `cbench-deadfn-libb@1.0.0`, in `src/codec.rs`. I did not open the source files myself, so this rests on the scanner's call chains.

- **Reachable:** HMAC-SHA256 at line 7, `Hmac::<Sha256>::new_from_slice(KEY)`. The call chain runs from `main` through `cbench_deadfn_liba.sign` and `cbench_deadfn_libb::codec.sign`. The scanner listed this call twice, as two findings for the same line, and I report it once.
- **Unreachable:** SHA-1 at line 18, `sha1::Sha1::digest(data)`. The scanner found no call path to it from the entry point.

```json
{"claims": [
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [7, 7], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```