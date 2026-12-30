The scanner inventory came back empty, with 0 findings. I read the source files directly instead. The only cryptography in a dependency is in `libc/libc.go`, and the application reaches it.

The call path is `main` → `run` → `liba.Seal` → `libb.Seal` → `libc.Mac`.

- **`libc/libc.go`, line 11:** `hmac.New(sha256.New, key)` creates an HMAC-SHA256 with a hard-coded key. It is reachable.
- **`libc/libc.go`, lines 12–13:** `mac.Write` and `mac.Sum` feed data into the HMAC and compute the tag. They belong to the same HMAC use as line 11, so I report lines 11–13 as one claim.

I found no cryptography in a dependency that the application never calls, so there are no unreachable claims. HMAC-SHA256 is a symmetric primitive and is not a quantum-vulnerable public-key algorithm.

I read the four Go files (`app/main.go`, `liba`, `libb`, `libc`). The `Bash` tool was denied, so I could not check `run.txt` or look for other files. I treated `liba`, `libb` and `libc` as the dependencies.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc/libc.go", "lines": [11, 13], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```