The application's entry point is `main`, which calls only `liba.Checksum`. That function calls `libb.Checksum`, which is a plain XOR loop with no cryptography. So none of the cryptography in the dependencies is reachable.

There are two cryptographic uses in the dependencies, both in `libb/codec.go`. I read the source only and did not build or run anything.

- **Unreachable:** `libb.Sign` (line 34) computes an HMAC with SHA-256. Only `liba.Sign` calls it, and nothing in the application calls `liba.Sign`.
- **Unreachable:** `libb.LegacyDigest` (line 48) computes a SHA-1 hash. Nothing calls it at all.

Line 34 is the `hmac.New(sha256.New, key)` call. I counted it as one HMAC use, with SHA-256 as its hash, rather than as two. The `mac.Write` and `mac.Sum` calls on lines 35–36 are part of the same operation.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [34, 34], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [48, 48], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```