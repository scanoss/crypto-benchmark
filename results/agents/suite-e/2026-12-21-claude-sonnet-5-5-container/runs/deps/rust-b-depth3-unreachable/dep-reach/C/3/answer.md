The only cryptography in the dependencies is one HMAC-SHA256 computation in `cbench-depth3-libc`, and the application never calls it. The scanner reported it twice, as two findings on the same line.

- **The call:** `libc/src/lib.rs` line 7 builds `Hmac::<Sha256>::new_from_slice(KEY)`. The `mac` function that contains it also updates and finalizes the MAC.
- **The chain:** `mac` is called by `libb::seal`, which is called by `liba::seal`, which is called by `run` in `app/src/main.rs`.
- **Why it is unreachable:** `run` is marked `#[allow(dead_code)]` and nothing calls it. `main` only prints "hello", so no path from the entry point reaches the HMAC.

I read the four source files directly and they agree with the scanner's "unreachable" verdict. I reported the use once, since both findings are the same call.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 7], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```