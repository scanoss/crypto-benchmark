The inventory has three findings inside dependencies, and none of them is reachable from the application's entry point. Two of them are the same call, so I report two uses.

All three are in `cbench-deadfn-libb@1.0.0`, which the application pulls in through `cbench-deadfn-liba@1.0.0`. The inventory marks each one unreachable.

- **HMAC-SHA256:** `src/codec.rs` line 7 builds the MAC with `Hmac::<Sha256>::new_from_slice(KEY)`. The scanner listed it twice (findings 1 and 2), so I report it once.
- **SHA-1:** `src/codec.rs` line 18 computes `sha1::Sha1::digest(data)`.

I did not read the source or the call graph myself. The verdicts rest on the scanner's reachability flag.

```json
{"claims": [
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [7, 7], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```