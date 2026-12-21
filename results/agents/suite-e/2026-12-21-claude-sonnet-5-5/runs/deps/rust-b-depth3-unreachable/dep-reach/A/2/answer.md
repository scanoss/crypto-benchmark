None of the dependency cryptography is reachable from the entry point. I found one cryptographic use in the dependencies, and `main` never calls it.

- **Entry point:** `app/src/main.rs` has a `main` that only prints "hello". It never calls `run`, which is marked `#[allow(dead_code)]`. `run` would call `cbench_depth3_liba::seal`.
- **Call chain:** `liba::seal` calls `libb::seal`, which calls `libc::mac` (the `cbench-depth3-libc` crate). `libc::mac` is the only place that does cryptography. It builds an `Hmac::<Sha256>` from a fixed key, updates it with the data and finalizes it, in `libc/src/lib.rs` lines 7–9. That is HMAC-SHA-256.
- **Verdict:** the chain starts at `run`, which nothing calls from `main`. So the HMAC call is **unreachable**.
- **Registry crates:** `hmac`, `sha2` and the other crates in `Cargo.lock` (`digest`, `block-buffer` and so on) aren't in the project directory. Their source isn't available to me, so I report no uses inside them. The HMAC-SHA-256 call is reported once, at its call site in `libc`.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```