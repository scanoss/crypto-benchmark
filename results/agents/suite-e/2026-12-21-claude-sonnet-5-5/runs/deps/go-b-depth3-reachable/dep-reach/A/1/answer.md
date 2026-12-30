The application reaches one cryptographic use in its dependencies. It never calls any other.

The call path is `app/main.go` `main` → `run` → `liba.Seal` → `libb.Seal` → `libc.Mac`. `libc.Mac` computes an HMAC with SHA-256 at `libc/libc.go` line 11, using a hardcoded key. The `mac.Write` and `mac.Sum` calls on lines 12 and 13 are part of the same HMAC computation, so I report them as one use on lines 11–13.

`liba` and `libb` only pass the data along and contain no cryptography of their own. I found no unreachable cryptographic uses in any dependency.

I couldn't run Bash in this environment, so I read the four source files directly. They are the whole project: `app`, `liba`, `libb` and `libc`.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 13], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```