The application never reaches any cryptography in its dependencies. The scanner inventory came back empty, so I read the source directly.

- **Where the crypto is:** the only cryptographic use is in the `cbench-depth3-libc` dependency, in `src/lib.rs` lines 7–9. `mac()` builds an HMAC-SHA256 with a hardcoded key, updates it with the data and finalizes it. The hash comes from the `sha2` crate and the HMAC from the `hmac` crate. Their sources are not on disk, so I could not inspect them.
- **The call chain:** `run()` in the app calls `liba::seal`, which calls `libb::seal`, which calls `libc::mac`.
- **Why it is unreachable:** `main()` only prints "hello". `run()` is marked `#[allow(dead_code)]` and nothing calls it, so no path from the entry point runs `mac()`.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```