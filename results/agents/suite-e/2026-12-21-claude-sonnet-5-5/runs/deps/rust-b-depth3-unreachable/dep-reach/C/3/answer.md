The application's only cryptographic use in a dependency is never called from its entry point.

- **The use:** `libc/src/lib.rs`, line 7, in the `cbench-depth3-libc` package. `mac()` builds an HMAC-SHA256 there with `Hmac::<Sha256>::new_from_slice`. The inventory reports it twice, once as HMAC-SHA256 and once as HMAC-Sha256. Both reports are the same call, so I list it once.
- **The call chain:** `libc::mac` is called by `libb::seal`, which is called by `liba::seal`. `app::run` calls `liba::seal`.
- **Why it is unreachable:** `main()` in `app/src/main.rs` only prints "hello". Nothing calls `run`, which is marked `#[allow(dead_code)]`. No call path from the entry point reaches the HMAC.

The inventory also marks both findings unreachable. I checked this against the source of the four crates.

```json
{"claims": [{"component": "pkg:cargo/cbench-depth3-libc@1.0.0", "file": "src/lib.rs", "lines": [7, 7], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```