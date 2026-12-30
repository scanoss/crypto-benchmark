Every cryptographic use in the dependencies is unreachable from the entry point. I read the source directly and did not build or run the application.

- **Entry point:** `main()` in `app/main.go` (lines 9–11) only calls `fmt.Println("hello")`.
- **Dead code:** `run()` (line 13) calls `liba.Seal`, but nothing calls `run()`, so the dependency chain is never entered.
- **Dependency chain:** `liba.Seal` calls `libb.Seal`, which calls `libc.Mac`.
- **Cryptography:** `libc.Mac` in `libc/libc.go` is the only cryptographic code in any dependency. At line 11, `hmac.New(sha256.New, key)` creates an HMAC-SHA256 with a hard-coded key. Lines 12–13 feed data into it and return the tag. I counted this as one HMAC use. `sha256.New` there is passed as a function value, not called on its own, so I did not list it as a separate hash use.
- **Verdict:** `libc.Mac` has no call path from `main`, so I marked it unreachable. It would become reachable only if `main` called `run`.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 13], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```