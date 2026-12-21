The one cryptographic use in the dependencies is unreachable from the application's entry point.

- **Where it is:** `libc/src/lib.rs` line 7 builds an HMAC-SHA256 with `Hmac::<Sha256>::new_from_slice(KEY)`. The `mac` function then updates and finalizes it on lines 8–9. The scanner reported this one call twice, as HMAC-SHA256 and HMAC-Sha256, so I report it once.
- **Call chain in the source:** `liba::seal` calls `libb::seal`, which calls `libc::mac`, which runs the HMAC.
- **Why it is unreachable:** `main` in `app/src/main.rs` only prints "hello". The function `run`, which calls `liba::seal`, is marked `#[allow(dead_code)]` and nothing calls it. No path from `main` reaches the HMAC.

```json
{"claims": [{"component": "pkg:cargo/cbench-depth3-libc@1.0.0", "file": "src/lib.rs", "lines": [7, 7], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"}]}
```