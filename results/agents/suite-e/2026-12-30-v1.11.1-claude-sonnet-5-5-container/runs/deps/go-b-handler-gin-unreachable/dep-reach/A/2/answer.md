The only cryptography I could see in the dependencies is one SHA-256 call in `libb`, and the application never reaches it.

- **What I could inspect:** `liba` and `libb`, which are local modules. The gin dependencies and their transitive packages are not installed. There is no vendor directory or module cache, so I did not look at them and report nothing from them.
- **The call:** `libb/libb.go` line 6 computes `sha256.Sum256(data)` inside `Digest`.
- **Why it is unreachable:** `Digest` is called only from `liba.Fingerprint`, which is called only from `fingerprint` in `app/main.go`. `main` registers only the `/health` route, so `fingerprint` is never registered or called. The call path from the entry point never gets to `Digest`.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```