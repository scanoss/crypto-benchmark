I'll rely on the inventory, which marks all three findings unreachable. Bash was denied, so I couldn't read the source to check them.

The inventory finds three cryptographic uses in the dependencies. All are in `cbench-deadfn-libb@1.0.0`, which the application reaches through `cbench-deadfn-liba@1.0.0`. The scanner found no call path from the entry point to any of them:

- **`src/codec.rs`, line 7:** HMAC-SHA256, from `Hmac::<Sha256>::new_from_slice`. The inventory lists it twice (findings 1 and 2), but it is one call, so I report it once.
- **`src/codec.rs`, line 18:** SHA-1, from `sha1::Sha1::digest`.

No dependency cryptography is reachable from the entry point.

```json
{"claims": [
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [7, 7], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```