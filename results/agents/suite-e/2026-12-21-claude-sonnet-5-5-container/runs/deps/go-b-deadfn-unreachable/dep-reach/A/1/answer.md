Main calls only `liba.Checksum`, which calls `libb.Checksum`. That function is a plain XOR loop with no cryptography.

All three cryptographic uses in the dependencies are unreachable from the entry point:

- `libb/codec.go` line 12 is `hmac.New(sha256.New, key)` inside `libb.Sign`. This is HMAC-SHA-256. `liba.Sign` calls it, but nothing on the path from `main` calls `liba.Sign`.
- The same call at line 12 also creates the SHA-256 hash. I list it as its own claim, since `sha256.New` is the hash object.
- `libb/codec.go` line 19 is `sha1.Sum(data)` inside `libb.LegacyDigest`. Nothing calls it at all.

I did not build or run anything. The verdicts come from reading the call graph across the three modules (`app`, `liba`, `libb`).

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```