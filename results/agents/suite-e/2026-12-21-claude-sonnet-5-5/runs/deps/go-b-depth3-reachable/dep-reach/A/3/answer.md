The application reaches one cryptographic use in its dependencies, and it never leaves one uncalled. I read the four source files directly. I did not build the project or run a call-graph tool.

The call chain is:
- `app/main.go` `main` calls `run`.
- `run` calls `liba.Seal`.
- `liba.Seal` calls `libb.Seal`.
- `libb.Seal` calls `libc.Mac`.
- `libc.Mac` is at `libc/libc.go` lines 10–14. It builds an HMAC-SHA-256 with `hmac.New(sha256.New, key)`, writes the data and returns the sum.

I report this as one HMAC claim. The `sha256.New` passed on line 11 is the hash that HMAC uses, so I did not list it as a second use. `liba` and `libb` contain no cryptographic calls of their own.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc/libc.go", "lines": [11, 13], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```