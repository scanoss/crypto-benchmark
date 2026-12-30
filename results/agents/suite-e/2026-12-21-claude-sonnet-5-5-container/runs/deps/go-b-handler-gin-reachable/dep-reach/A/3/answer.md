Gin and the other third-party modules aren't installed here, so I can't see any of their source. The only dependency code I can read is `liba` and `libb`, which are local modules.

The one cryptographic use I saw in a dependency is reachable:

- **Call path:** `main` registers `/fingerprint`. The handler `fingerprint` calls `liba.Fingerprint`, which calls `libb.Digest`.
- **The use:** `libb.Digest` calls `sha256.Sum256` at `libb/libb.go` line 7, hashing the request data with SHA-256.
- **Run output:** `run.txt` shows `200 2cf24dba…9824`. That is the SHA-256 of "hello", so the path runs.

Nothing else is claimed. The third-party modules in `go.mod` (gin, `golang.org/x/crypto`, quic-go and others) are not on disk. I did not report any cryptography in them because I did not see a call through a tool. Any such calls are unverified, not shown to be unreachable.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [7, 7], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```