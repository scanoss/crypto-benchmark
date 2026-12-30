Line numbers in the output are cumulative across files; libc.go's own numbering: the `hmac.New` call is on line 11 of libc.go (package=1, blank, import 3–6, blank, var 8, blank, func 10, call 11).

The application's entry point is `main`. It calls `run`, then `liba.Seal`, then `libb.Seal`, then `libc.Mac`. `libc.Mac` computes an HMAC with SHA-256, so that use is reachable. The other two libraries make no cryptographic calls of their own. Nothing else in the dependencies uses cryptography, so there are no unreachable uses.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```