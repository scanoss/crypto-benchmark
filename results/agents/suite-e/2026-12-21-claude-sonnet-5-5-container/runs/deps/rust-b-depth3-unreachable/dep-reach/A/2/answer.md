Nothing in the dependencies is reachable from the application's entry point. The only cryptography is one HMAC-SHA-256 computation in `libc`, and no call path from `main` runs it.

- **Entry point:** `main` in `app/src/main.rs` only prints "hello". The function `run`, which would call `cbench_depth3_liba::seal`, is marked `#[allow(dead_code)]` and nothing calls it.
- **Call chain:** the chain `liba::seal` → `libb::seal` → `libc::mac` exists. Since `run` is never called, that chain is never entered.
- **The use itself:** `libc/src/lib.rs` lines 26–28 build `Hmac::<Sha256>::new_from_slice(KEY)`, update it with the data, and finalize it. I report this as one HMAC-SHA-256 use, and I did not split out SHA-256 as a separate use. It is a type parameter, not a call of its own.
- **Not checked:** the sources of the `hmac` and `sha2` crates are not on this machine, and I did not search them for further uses.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [26, 28], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```