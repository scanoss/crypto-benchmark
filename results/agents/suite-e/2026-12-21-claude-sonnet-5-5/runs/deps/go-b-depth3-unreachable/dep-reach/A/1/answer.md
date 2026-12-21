The only cryptography in the dependencies is one HMAC-SHA256 computation in `libc`, and the application never reaches it. `main` only prints "hello". The call chain `run` → `liba.Seal` → `libb.Seal` → `libc.Mac` exists, but nothing calls `run`, so no path from the entry point reaches it. I read all the source files and did not build or run anything.

The use is in `libc/libc.go`, where `Mac` calls `hmac.New(sha256.New, key)` on line 11. I reported it as one claim covering the HMAC keyed with SHA-256, so I did not list the SHA-256 constructor as a separate use. `mac.Write` and `mac.Sum` on lines 12–13 are part of the same operation.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 13], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```