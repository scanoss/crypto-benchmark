The inventory lists one cryptographic use in the dependencies, in `libc` (`libc.go`, line 11). The application reaches it from its entry point through this call chain: `app.run`, then `liba.Seal`, then `libb.Seal`, then `libc.Mac`, then `hmac.New`.

The scanner reports that one line as two findings: HMAC and the SHA-256 hash passed to it. I've kept both as claims. The inventory shows no unreachable cryptography in the dependencies. I didn't open the source files myself, so this rests on the scanner's output.

```json
{"claims": [{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}, {"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```