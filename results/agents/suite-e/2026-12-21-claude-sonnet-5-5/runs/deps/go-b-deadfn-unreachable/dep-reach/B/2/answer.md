The inventory lists three cryptographic uses in the application's dependencies. All three are in `libb`, and none can be reached from the entry point. `libb` is a transitive dependency, pulled in through `liba`. The scanner marks all three as unreachable. I didn't open the source myself.

- **HMAC with SHA-256:** `codec.go`, line 12, `hmac.New(sha256.New, key)`. This one line produced two findings, the HMAC and the SHA-256 hash, so I report it as two claims.
- **SHA-1:** `codec.go`, line 26, `sha1.Sum(data)`.

The inventory shows no reachable cryptography in any dependency. It also shows no asymmetric cryptography, so nothing here is exposed to a quantum attack on key exchange or signatures. SHA-1 is a weak hash, but the code that uses it is never called.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```