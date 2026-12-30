The application's entry point is `app/main.go`. It calls `liba.Sign`, and that calls `libb.Sign`. I found two cryptographic uses in the dependencies, both in `libb/codec.go`:

- **Reachable:** `libb/codec.go` line 12 calls `hmac.New(sha256.New, key)`, which is HMAC-SHA-256. It sits on the path `main` → `liba.Sign` → `libb.Sign`.
- **Unreachable:** `libb/codec.go` line 26 calls `sha1.Sum(data)` inside `LegacyDigest`. No function in `liba` or `app` calls `LegacyDigest`.

`libb.Checksum` is a plain XOR loop and uses no cryptography. I only read the source and didn't build or run anything.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```