The inventory lists three cryptographic uses in the dependencies. All three are in `codec.go` of `libb@v1.0.0` (`example.com/cbench/deadfn/libb`), a transitive dependency reached through `liba`. I relied on the scanner's reachability data and did not read the source files myself.

**Reachable** (call chain `main` → `liba.Sign` → `libb.Sign` → `crypto/hmac.New`):
- **HMAC-SHA-256, line 12:** `hmac.New(sha256.New, key)` computes a MAC.
- **SHA-256, line 12:** the same call, which also fixes SHA-256 as the hash.

**Unreachable:**
- **SHA-1, line 26:** `sha1.Sum(data)` computes a hash. The scanner found no call path to it from the entry point.

None of these three uses is quantum-vulnerable public-key cryptography. The scanner marks all three as not applicable for post-quantum status.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```