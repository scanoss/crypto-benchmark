The only cryptographic use I could see in the dependencies is unreachable from the entry point.

- **Entry point:** `main` in `app/main.go` registers only the `/health` route. The `fingerprint` handler is defined (line 34) but never registered. That means `liba.Fingerprint` and `libb.Digest` are never called from `main`. A request to `/fingerprint?data=hello` just gets a 404.
- **The use:** `libb/libb.go` line 6 calls `sha256.Sum256`. It is SHA-256 hashing, and it is unreachable.
- **`liba`:** `liba/liba.go` only calls `libb.Digest`. It has no cryptographic call of its own, so I made no claim for it.
- **Other dependencies:** The third-party modules in `go.mod` aren't on disk. Those include gin, `golang.org/x/crypto`, quic-go and the mongo driver. I couldn't inspect their source, and I only report uses I've seen through a tool. If they hold cryptographic calls, this answer doesn't cover them.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```