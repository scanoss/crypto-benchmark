The inventory lists two cryptographic uses in the dependencies. Both are in `libc.go`, at line 11, in `example.com/cbench/depth3/libc@v1.0.0`. Both are reachable from the entry point.

The call chain is `app.run` → `liba.Seal` → `libb.Seal` → `libc.Mac` → `hmac.New(sha256.New, key)`.

- **HMAC-SHA256:** `hmac.New` computes a MAC.
- **SHA-256:** the hash is passed into that same `hmac.New` call. I report it as its own claim because the inventory does.

The inventory reports no unreachable uses.

I relied on the inventory's call chains and did not open the source files myself.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}
]}
```