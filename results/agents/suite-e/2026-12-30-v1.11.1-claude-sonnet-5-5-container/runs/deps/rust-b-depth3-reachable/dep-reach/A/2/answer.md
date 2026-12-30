The application reaches one cryptographic use in its dependencies, an HMAC-SHA-256 in `libc`. I found nothing the application never calls.

The call chain is `app::main` → `run` → `cbench_depth3_liba::seal` → `cbench_depth3_libb::seal` → `cbench_depth3_libc::mac`. In `libc/src/lib.rs`, `mac` builds an `Hmac::<Sha256>` from a fixed key, updates it with the data and finalizes it. That is lines 7–9 of the file, and I report it as one HMAC claim.

The `hmac` 0.12.1 and `sha2` 0.10.8 sources are not in the environment: no cargo registry or vendor directory exists, and the build is offline. I therefore couldn't read the code inside those two crates. I report no uses from them, and I don't know whether they contain other cryptographic calls.

`liba` and `libb` only forward the call and contain no cryptography of their own.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```