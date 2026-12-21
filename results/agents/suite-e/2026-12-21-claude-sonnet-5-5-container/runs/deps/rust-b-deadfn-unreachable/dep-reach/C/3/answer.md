All three cryptographic uses in the dependencies are unreachable from the application's entry point. They are all in one transitive dependency, `cbench-deadfn-libb@1.0.0`, which the application pulls in through `cbench-deadfn-liba`. I took reachability from the scanner's inventory and did not read the source or trace call paths myself.

- **`src/codec.rs`, line 7:** HMAC-SHA256, created with `Hmac::<Sha256>::new_from_slice(KEY)`. The scanner listed this twice, as findings 1 and 2, but it is one call, so I report it once.
- **`src/codec.rs`, line 18:** SHA-1 digest, computed with `sha1::Sha1::digest(data)`.

No cryptography in the dependencies is reachable.

```json
{"claims": [
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [7, 7], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```