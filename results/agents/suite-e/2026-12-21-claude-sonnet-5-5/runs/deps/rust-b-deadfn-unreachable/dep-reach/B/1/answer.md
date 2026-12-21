The inventory lists three cryptographic uses in the dependencies. All three are in `cbench-deadfn-libb`, which the application reaches through `cbench-deadfn-liba`. The scanner marks all three unreachable, so no call path from the entry point runs any of them. I did not check the call graph myself beyond what the inventory reports.

- **HMAC-SHA256** at `src/codec.rs` line 7, a MAC tag computed with `Hmac::<Sha256>::new_from_slice`. The scanner records this one as two findings (ids 1 and 2), but it is a single call, so I report it once.
- **SHA-1** at `src/codec.rs` line 18, a digest from `sha1::Sha1::digest`.

No dependency cryptography is reachable. Neither use involves a public-key algorithm, so none of it is exposed to quantum attack on key exchange or signatures. SHA-1 is a weak hash, but it is never called.

```json
{"claims": [
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [7, 7], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```