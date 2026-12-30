The only cryptographic use in the dependencies is in `libc`, and the application never reaches it. `main` only prints "hello". The function `run` calls `liba.Seal`, but nothing calls `run`, so it is dead code.

The chain `run` → `liba.Seal` → `libb.Seal` → `libc.Mac` ends in `libc/libc.go:11`, an HMAC-SHA256 computed with a hardcoded key. That chain is never entered from `main`, so I mark the use unreachable.

I could only read the files, not build or run anything. I read the call graph by hand from the source.

`liba/liba.go` and `libb/libb.go` contain no cryptographic calls of their own. `libc/libc.go` line 11 builds `hmac.New(sha256.New, key)`. That one call is the HMAC use. The `Write` and `Sum` calls on lines 12–13 are the same operation, so I report them once.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```