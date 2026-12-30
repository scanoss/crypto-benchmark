None of the cryptography in this application's dependencies is reachable from its entry point. I found one cryptographic use, and it is unreachable.

- **Entry point:** `main` in `app/src/main.rs` only prints "hello". The function `run`, which calls `cbench_depth3_liba::seal`, is marked `#[allow(dead_code)]` and nothing calls it.
- **Call chain:** `liba::seal` calls `libb::seal`, which calls `libc::mac`. This chain is only entered from the dead `run`, so no path from `main` reaches it.
- **The use:** `libc::mac` in `libc/src/lib.rs`, lines 7–9, computes HMAC-SHA-256 over the input with a hardcoded key. Because the chain above is never entered, I marked it unreachable.
- **Not covered:** `hmac` and `sha2` are pinned in `Cargo.lock`, but their sources are not in the local cargo registry. I did not use the network, so I could not read them and report no uses inside them. The other locked packages are `block-buffer`, `cfg-if`, `cpufeatures`, `crypto-common`, `digest`, `generic-array`, `libc`, `subtle`, `typenum` and `version_check`. I did not inspect those either.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```