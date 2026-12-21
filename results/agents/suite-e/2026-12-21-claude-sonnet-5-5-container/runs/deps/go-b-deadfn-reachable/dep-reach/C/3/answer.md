The scanner found three cryptographic uses in the dependencies. All three are in `codec.go` of `libb` v1.0.0, which is pulled in through `liba`. I did not open the source myself, so the verdicts rest on the scanner's call chains.

**Reachable.** The call chain `liba.Sign` → `libb.Sign` → `crypto/hmac.New` starts at `main`. It covers two uses, both on line 12 (`hmac.New(sha256.New, key)`):
- HMAC-SHA256, used as a MAC.
- SHA-256, the hash that HMAC is built on.

**Unreachable.** `sha1.Sum(data)` on line 26 is SHA-1 hashing. The scanner found no call path to it from the entry point.

None of these three uses involves public-key cryptography, so none is exposed to a quantum attack. The scanner marks all three post-quantum status "not applicable".

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```