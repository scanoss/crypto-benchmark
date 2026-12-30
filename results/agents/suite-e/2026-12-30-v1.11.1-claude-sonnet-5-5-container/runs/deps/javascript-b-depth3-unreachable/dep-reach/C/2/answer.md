The application's entry point is `app/index.js`. It imports `liba` and defines `run()`, which calls `liba.seal`. But `main()` is the only function it executes, and `main()` just logs "hello". Nothing calls `run()`. So the chain `liba.seal`, then `libb.seal`, then `libc.mac`, then `createHmac` is never executed. This matches the scanner's "unreachable" result.

The dependencies contain one cryptographic use, an HMAC-SHA-256 computed with `crypto.createHmac` in `cbench-depth3-libc`. It is unreachable. The path to it is `cbench-depth3-liba`, then `cbench-depth3-libb`, then `cbench-depth3-libc`.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```