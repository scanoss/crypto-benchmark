Only the local modules `liba` and `libb` are on disk. The third-party modules (gin, quic-go, x/crypto and others) are not downloaded, so I could not inspect them. I report only the one use I saw, and it is unreachable.

- **Entry point:** `main` in `app/main.go` registers a single route, `/health`, which only writes "ok". It runs the gin server when given `serve`. Otherwise it sends one in-process request to `/fingerprint?data=hello`, which has no route and returns 404. `run.txt` shows the same 404.
- **The use:** `libb/libb.go` line 6 calls `sha256.Sum256`. It is reached only through `libb.Digest`, which `liba.Fingerprint` calls.
- **Why it is unreachable:** `liba.Fingerprint` is called only from the `fingerprint` handler in `app/main.go`, and that handler is never registered on the router. No call path from `main` reaches the SHA-256 call.
- **Not covered:** the gin dependency tree may contain other cryptographic calls, such as TLS in `net/http` or quic-go. They are not downloaded here, so I did not report them.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```