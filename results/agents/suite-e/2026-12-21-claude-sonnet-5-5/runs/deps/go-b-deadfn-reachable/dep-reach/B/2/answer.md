The inventory shows two reachable cryptographic uses and one unreachable use. All three are in `codec.go` in the dependency `libb`, which `liba` pulls in.

**Reachable.** The call path is `liba.Sign`, then `libb.Sign`, then `crypto/hmac.New`.
- `codec.go` line 12, `hmac.New(sha256.New, key)`, is an HMAC-SHA256 MAC.
- The same line also uses SHA-256 as the hash inside that HMAC. The scanner lists it as its own finding, so I report it as a second claim.

**Unreachable.** `codec.go` line 26, `sha1.Sum(data)`, is a SHA-1 hash. The scanner found no call path to it from the entry point.

None of the three uses is a public-key algorithm, so none is quantum-vulnerable in the Shor's-algorithm sense. SHA-1 is weak for other reasons, but the application never calls it.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```