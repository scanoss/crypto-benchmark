The only third-party source I could read is in the project directory. It holds two local dependencies, `liba` and `libb`. The installed gin, quic-go and x/crypto sources are outside the directory I'm allowed to read. I couldn't audit them, so this answer covers only `liba` and `libb`.

**Reachable**
- `libb/libb.go` line 6 calls `sha256.Sum256`, which is SHA-256 hashing.
- The call path is `main` → `r.GET("/fingerprint", fingerprint)` → `fingerprint` → `liba.Fingerprint` (`liba/liba.go`) → `libb.Digest`.
- The `/fingerprint` route is registered in `main`. The app also calls it in process when run without `serve`.

**Unreachable**
- I found no cryptographic use in `liba`. It only forwards to `libb`.
- I didn't check gin's transitive dependencies for cryptographic uses, so I can't say which ones are reachable or unreachable. These include `golang.org/x/crypto`, `quic-go` and `mongo-driver`.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```