The inventory lists two cryptographic uses in the application's dependencies. Both are in `cbench-deadfn-libb@1.0.0`, which the application reaches through `cbench-deadfn-liba@1.0.0`. The scanner marks both as unreachable, so no call path from the application's entry point runs either one. Both sit in `codec.js`, and the call chain given for each is `codec.digest`.

- **Line 6:** `crypto.createHmac('sha256', KEY)` computes an HMAC-SHA-256 tag. It is unreachable.
- **Line 18:** `crypto.createHash('sha1')` computes a SHA-1 digest. It is unreachable.

No dependency cryptography is reachable. I took the reachability verdicts from the scanner's output and did not check the call paths myself.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```