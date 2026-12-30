The application never reaches any cryptography in its dependencies. The scanner inventory came back empty, so I read the source files directly.

- `app/src/main.rs`: `main` only prints "hello". The function `run` calls `cbench_depth3_liba::seal`, but nothing calls `run`, and it is marked `#[allow(dead_code)]`.
- The dependency chain is `liba::seal`, then `libb::seal`, then `libc::mac`. That last function is the only cryptographic use I found.
- `libc/src/lib.rs` lines 7–9: `libc::mac` computes HMAC-SHA-256 with a hard-coded key. It runs `Hmac::<Sha256>::new_from_slice`, then `update`, then `finalize`. No call path from `main` reaches it, so it is unreachable.

I did not look inside the `hmac` and `sha2` crates. Bash was denied, so I couldn't locate their sources. I only report the call site in `libc`, where the use starts.

```json
{"claims": [{"component": "cbench_depth3_libc", "file": "libc/src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```