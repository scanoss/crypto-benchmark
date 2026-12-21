The application never reaches the one cryptographic use in its dependencies. It is an HMAC-SHA256 call in `cbench-depth3-libc`, and it is unreachable.

- **Where the use is:** `libc/src/lib.rs`, line 7, `Hmac::<Sha256>::new_from_slice(KEY)`. The `mac` function around it computes the tag with `update` and `finalize`. The scanner reported this one call twice, as "HMAC-SHA256" and "HMAC-Sha256", so I report it once.
- **Call chain in the dependencies:** `liba::seal` calls `libb::seal`, which calls `libc::mac`, which runs the HMAC.
- **Why it is unreachable:** `main` in `app/src/main.rs` only prints "hello". The `run` function calls `cbench_depth3_liba::seal`, but it is marked `#[allow(dead_code)]` and nothing calls it. No path from `main` gets to the HMAC.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 7], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```