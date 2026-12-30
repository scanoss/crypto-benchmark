The inventory tool returned no findings, so I read the source directly. The application's entry point never reaches any cryptography in its dependencies.

**What `main` calls:** `app/main.go` calls only `liba.Checksum`. That function calls `libb.Checksum`, which is an XOR loop over the bytes and not cryptography.

**Unreachable uses:** both are in `libb/codec.go`, in the dependency `example.com/cbench/deadfn/libb`.
- **HMAC-SHA256:** `libb.Sign` (line 34) calls `hmac.New(sha256.New, key)`. `liba.Sign` wraps it, but nothing calls `liba.Sign`.
- **SHA-1:** `libb.LegacyDigest` (line 48) calls `sha1.Sum`. Nothing calls it.

**Reachable uses:** none.

I counted the HMAC and SHA-256 on line 34 as one use. `sha256.New` there is passed to `hmac.New` as a function value and isn't a separate call.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [34, 34], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [48, 48], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```