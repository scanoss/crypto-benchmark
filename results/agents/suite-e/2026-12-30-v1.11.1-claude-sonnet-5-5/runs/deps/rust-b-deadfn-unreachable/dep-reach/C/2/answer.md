Main calls only `checksum`, which is an XOR and not cryptographic. The crypto in libb's codec.rs is never called from main.

The inventory scanner returned no findings. I read the source directly to get this result. I did not read the sources of the `hmac`, `sha2` and `sha1` crates themselves, so I report only the call sites in libb.

- **`app/src/main.rs`**: `main` calls `cbench_deadfn_liba::checksum`. That calls `libb::codec::checksum`, a plain XOR fold.
- **`libb/src/codec.rs` lines 7–9**: `sign` computes HMAC-SHA256. `liba::sign` calls it, but nothing reachable from `main` calls `liba::sign`, so it is unreachable.
- **`libb/src/codec.rs` line 18**: `legacy_digest` computes SHA-1. Nothing calls it, so it is unreachable.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```