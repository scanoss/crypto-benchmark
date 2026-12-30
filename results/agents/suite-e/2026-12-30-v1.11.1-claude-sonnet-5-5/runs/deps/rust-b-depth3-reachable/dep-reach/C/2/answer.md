The application reaches one cryptographic use in its dependencies, and it never calls any other. The scanner inventory came back empty, so I read the source of the application and its path dependencies directly.

The call path is `app::main` → `run` → `cbench_depth3_liba::seal` → `cbench_depth3_libb::seal` → `cbench_depth3_libc::mac`. `mac` computes an HMAC-SHA256 with a hardcoded key in `libc/src/lib.rs`, lines 7–9. HMAC and SHA-256 are symmetric primitives, so they are not a quantum-vulnerable public-key use.

I did not inspect the `hmac` and `sha2` crates themselves. They are not vendored here (the build is offline), so I report no uses inside them. The only reachable use I saw is the call into them from `cbench-depth3-libc`.

`liba` and `libb` contain no cryptography of their own. I found no unreachable cryptographic use in the dependencies I could read.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```