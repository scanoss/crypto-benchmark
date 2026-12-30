The only dependency source I could see is the two local modules, `liba` and `libb`. The module cache is empty, so the third-party packages (gin, quic-go, x/crypto and the rest) aren't installed here. I can't report uses inside them, because I haven't seen them through a tool.

The one cryptographic use in the visible dependencies is in `libb`:

- `libb/libb.go` line 6 calls `sha256.Sum256`, which is SHA-256.
- It is **reachable**. `main` registers the `fingerprint` handler. That handler calls `liba.Fingerprint`, which calls `libb.Digest`, which makes the SHA-256 call. The default no-`serve` path runs this handler in process.
- `run.txt` shows the digest `2cf24dba…9824`, which is the SHA-256 of "hello". That matches this path.

I found no unreachable uses, but that only covers the visible code.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```