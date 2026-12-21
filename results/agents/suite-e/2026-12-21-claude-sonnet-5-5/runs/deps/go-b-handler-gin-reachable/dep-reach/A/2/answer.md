I could only inspect the project directory. The third-party modules that gin pulls in (quic-go, x/crypto, mongo-driver and others) aren't in it, and I couldn't read the module cache. So this answer covers only `liba` and `libb`, the two local dependencies. I haven't audited the third-party modules, so there may be cryptographic uses in them that this answer doesn't list.

**Reachable**
- The entry point is `main` in `app/main.go`. It registers the `/fingerprint` handler and also calls it in process through `r.ServeHTTP`.
- `fingerprint` calls `liba.Fingerprint`, which calls `libb.Digest`.
- `libb.Digest` calls `sha256.Sum256` at `libb/libb.go` line 6. This is a SHA-256 hash, and a call path from `main` reaches it.

**Unreachable**
- I found no cryptographic use in `liba/liba.go`. It only forwards to `libb`.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```