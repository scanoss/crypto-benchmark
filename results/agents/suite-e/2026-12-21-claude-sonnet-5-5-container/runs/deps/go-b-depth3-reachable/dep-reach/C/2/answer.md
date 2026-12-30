The inventory lists two cryptographic uses in the dependencies, and both are reachable. They are on the same line of one file, `libc.go`, in `libc`. The call at line 11 is `hmac.New(sha256.New, key)`.

The call path from the entry point is `app.run` → `liba.Seal` → `libb.Seal` → `libc.Mac` → `hmac.New`.

I found no unreachable cryptographic uses. I relied only on the inventory and did not open the source files myself.

- **HMAC-SHA256:** `libc.go` line 11 computes a MAC.
- **SHA-256:** the same call at line 11 supplies the hash for the HMAC.

Both are symmetric primitives, so neither is affected by a post-quantum migration.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}
]}
```