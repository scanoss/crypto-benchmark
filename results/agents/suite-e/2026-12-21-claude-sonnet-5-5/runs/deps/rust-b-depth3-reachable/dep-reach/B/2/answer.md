The inventory shows one cryptographic use in the dependencies, and the application reaches it. It is an HMAC-SHA256 computation at `src/lib.rs` line 7 in `cbench-depth3-libc`. The scanner reported it twice (findings 1 and 2), and I counted it once.

The call chain is `cbench-depth3-app.run`, then `cbench_depth3_liba.seal`, then `cbench_depth3_libb.seal`, then `cbench_depth3_libc.mac`, which builds the `Hmac::<Sha256>` object. HMAC-SHA256 is a symmetric MAC and is not affected by quantum attacks in the way public-key algorithms are.

The inventory lists no unreachable cryptography. I did not open the source files and relied only on the scanner's findings.

```json
{"claims": [{"component": "pkg:cargo/cbench-depth3-libc@1.0.0", "file": "src/lib.rs", "lines": [7, 7], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```