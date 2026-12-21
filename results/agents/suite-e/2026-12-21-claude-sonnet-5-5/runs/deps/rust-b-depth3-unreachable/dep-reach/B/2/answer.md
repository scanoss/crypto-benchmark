The inventory shows one cryptographic use in the dependencies, and the scanner marks it unreachable. It is an HMAC-SHA256 computation in `cbench-depth3-libc`, at `src/lib.rs` line 7. The dependency chain is liba → libb → libc. The scanner reported it twice (findings 1 and 2), but both point to the same call, so I list it once. I did not check the call path myself, so "unreachable" is the scanner's verdict.

```json
{"claims": [{"component": "pkg:cargo/cbench-depth3-libc@1.0.0", "file": "src/lib.rs", "lines": [7, 7], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```