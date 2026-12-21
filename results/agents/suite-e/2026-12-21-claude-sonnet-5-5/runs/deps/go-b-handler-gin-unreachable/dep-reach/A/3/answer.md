The only cryptographic use I could see in the dependencies is the SHA-256 call in `libb`, and the application never reaches it.

- **The call:** `libb/libb.go` line 6 calls `sha256.Sum256`. It sits in `libb.Digest`, which `liba.Fingerprint` calls.
- **Why it is unreachable:** the only caller of `liba.Fingerprint` is `fingerprint` in `app/main.go`. That handler is never registered on the router. `main` registers only `/health`, so no path from `main` runs it.
- **The `/fingerprint` request:** in the no-argument branch, `main` sends a request for `/fingerprint?data=hello`. With no such route, gin answers 404, so it doesn't reach the handler either.
- **Other dependencies:** I did not inspect gin, x/crypto, quic-go and the other modules in `go.mod`. Their sources are not in the project directory, and I had no shell access to look for a module cache. I report no uses there, because I did not see any through a tool. That leaves their reachable crypto, if any, unlisted.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```