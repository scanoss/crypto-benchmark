The scanner inventory came back empty, so I read the source directly. The dependency chain is app → liba → libb → libc, and libc is the only one that does any cryptography.

`libc/libc.go` line 11 calls `hmac.New(sha256.New, key)`, which is HMAC-SHA256. The same function then calls `Write` and `Sum`.

That use is **unreachable**. `main()` only prints "hello". The only call into the dependencies is `liba.Seal`, and it sits in `run()`, which nothing calls. So no call path from the entry point reaches `libc.Mac`.

The chain `run` → `liba.Seal` → `libb.Seal` → `libc.Mac` is intact. It just never starts from `main`.

I reported one claim for the HMAC and none for the SHA-256, since `sha256.New` is passed to `hmac.New` as a function value. Neither `liba` nor `libb` contains a cryptographic call of its own. I did not compile the project or run a call-graph tool. The verdict comes from reading the four files.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 13], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```