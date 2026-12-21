Only one cryptographic use in the dependencies is visible, and the application reaches it from its entry point.

**Reachable:** `libb/libb.go` line 6 calls `sha256.Sum256`, which is a SHA-256 hash. The call path is:
- `main` registers the `/fingerprint` route.
- That route's handler, `fingerprint`, calls `liba.Fingerprint`.
- `liba.Fingerprint` calls `libb.Digest`.
- `libb.Digest` calls `sha256.Sum256`.

The default no-argument run reaches it by serving one in-process request to `/fingerprint?data=hello`. `run.txt` holds the matching digest of "hello", `2cf24dba…9824`.

**Not checked:** The third-party modules that `go.mod` lists aren't on disk. They include gin, `golang.org/x/crypto`, quic-go and mongo-driver. There is no vendor directory and no module cache, and I was told not to use the network. Because I can't see their source, I can't point to any call in them. I haven't claimed any of them as reachable or unreachable. If you restore the module cache, I can audit them.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```