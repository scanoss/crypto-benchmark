The application reaches one cryptographic use in its dependencies, and no dependency crypto is unreachable.

The call chain is `main` → `run` → `liba.Seal` → `libb.Seal` → `libc.Mac`. `libc.Mac` calls `hmac.New(sha256.New, key)` at `libc/libc.go` line 11, so it is an HMAC-SHA-256 MAC. `libc.go` lines 12–13 write the data and return the digest. They are part of the same operation, so I report the whole thing as one claim.

I read all four Go source files (`app`, `liba`, `libb`, `libc`) and found no other calls in the dependencies. I didn't build or run anything.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 13], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```