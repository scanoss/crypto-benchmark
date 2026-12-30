The application never reaches any dependency cryptography. `main` only prints "hello". It never calls `run`, which is marked `#[allow(dead_code)]` and is the only caller of the dependency chain.

The dependency chain is `app::run` → `liba::seal` → `libb::seal` → `libc::mac`. `libc::mac` in `libc/src/lib.rs` is the only cryptographic use I found. It builds an HMAC-SHA-256 with a hardcoded key, then updates and finalizes it (lines 7–9). Since no path from `main` reaches it, I marked it unreachable.

`liba` and `libb` contain no cryptographic calls of their own. They only forward the call.

I read only the local sources for the application and these three crates. The `hmac` and `sha2` crate sources weren't available, so I didn't check their internals. I counted the SHA-256 use as part of the HMAC call rather than as a separate claim.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```