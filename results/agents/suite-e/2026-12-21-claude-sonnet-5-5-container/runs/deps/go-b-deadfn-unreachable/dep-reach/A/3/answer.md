Neither of the two cryptographic uses in the dependencies is reachable from the application's entry point.

The entry point is `main()` in `app/main.go`. It calls only `liba.Checksum`, which calls `libb.Checksum`. That function is a plain XOR loop with no cryptography.

- **HMAC-SHA256, `libb/codec.go` line 12:** `hmac.New(sha256.New, key)` sits inside `libb.Sign`. Only `liba.Sign` calls it, and nothing reachable from `main` calls `liba.Sign`, so it is unreachable. I recorded it as one HMAC claim. `sha256.New` is passed as a function value on the same line, so I did not count it separately.
- **SHA-1, `libb/codec.go` line 26:** `sha1.Sum(data)` sits inside `libb.LegacyDigest`. Nothing calls that function, so it is unreachable.

Both paths are relative to the `libb` dependency root.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```