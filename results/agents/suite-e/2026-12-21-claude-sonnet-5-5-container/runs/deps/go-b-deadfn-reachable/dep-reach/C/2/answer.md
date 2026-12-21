The inventory shows three cryptographic uses in the dependencies, all in `codec.go` of `libb` v1.0.0. `libb` is a transitive dependency reached through `liba`. I took the reachability verdicts from the inventory's call chains and did not open the source files myself.

**Reachable** (call path from `main`: `liba.Sign` → `libb.Sign` → `crypto/hmac.New`):
- `codec.go` line 12 calls `hmac.New(sha256.New, key)`, which is an HMAC-SHA256 MAC.
- The same call on line 12 also uses SHA-256 as the hash. I report it as a separate claim because the inventory lists it as a separate finding.

**Unreachable:**
- `codec.go` line 26 calls `sha1.Sum(data)`, which is a SHA-1 hash. The inventory finds no call path to it from the entry point.

None of these three uses is public-key cryptography, so none is exposed to a quantum attack in the way RSA or elliptic-curve algorithms are. SHA-1 is weak for other reasons, but that code is never called.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```