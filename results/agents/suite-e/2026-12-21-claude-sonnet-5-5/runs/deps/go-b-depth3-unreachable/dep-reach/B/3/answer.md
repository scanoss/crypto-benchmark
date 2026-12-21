The inventory shows one cryptographic call in the dependencies, and the application never reaches it. I did not open the full call chain for either finding. The verdicts come from the scanner's reachability field.

The call is in `libc` v1.0.0. The dependency path is liba → libb → libc. `libc.go` line 11 runs `hmac.New(sha256.New, key)`, which is an HMAC built on SHA-256. The scanner lists it as two findings, one for HMAC and one for SHA-256, and I kept both as claims. Both are marked **unreachable**, so no call path from the entry point runs them.

Neither algorithm is a post-quantum concern. HMAC-SHA-256 is symmetric and the scanner marks it "not_applicable". No dependency call is reachable, so nothing here needs migration work.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}
]}
```