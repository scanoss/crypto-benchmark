The inventory lists three cryptographic uses in the dependencies. All three are in `codec.go` in `libb`, which `liba` pulls in. I took the reachability verdicts from the scanner's call chains and didn't check them against the source.

**Reachable.** The call chain is `liba.Sign`, then `libb.Sign`, then the crypto call, and the entry kind is `main`.
- `codec.go` line 12 calls `hmac.New(sha256.New, key)`. That is one HMAC use and one SHA-256 use.
- I report these as two claims on the same line, because the scanner lists them as two findings.

**Unreachable.** No call path from the entry point reaches it.
- `codec.go` line 26 calls `sha1.Sum(data)`, which is SHA-1 hashing.

None of these three uses is public-key cryptography, so none is directly exposed to a quantum attacker. SHA-1 is weak anyway, but this code never runs.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```