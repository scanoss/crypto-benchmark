Only one dependency, `cbench-deadfn-libb`, contains cryptographic calls. I read the source of the app and its path dependencies, because the inventory tool returned no findings. The registry crates (`hmac`, `sha1`, `sha2`) aren't downloaded, since the build is offline. So I could only look at the calls in `libb`, not inside those crates.

- **Reachable:** `main` calls `liba::sign`. That calls `libb::codec::sign`, which computes HMAC-SHA-256 with a hard-coded key (`libb/src/codec.rs`, lines 7–9).
- **Unreachable:** `legacy_digest` computes SHA-1 (`libb/src/codec.rs`, line 18). Nothing calls it, and `liba` doesn't re-export it.
- **Not cryptographic:** `checksum` is a plain XOR fold, so I didn't report it.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```