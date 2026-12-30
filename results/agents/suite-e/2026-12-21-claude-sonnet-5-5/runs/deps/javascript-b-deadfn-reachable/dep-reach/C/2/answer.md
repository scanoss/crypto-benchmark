I used the scanner's inventory for this answer. I couldn't open the source files because shell access was denied. Both findings are in one dependency, `cbench-deadfn-libb@1.0.0`, which the application reaches through `cbench-deadfn-liba`.

- **Reachable:** `codec.js` line 6 computes an HMAC-SHA-256 with `crypto.createHmac`. The call path is `app index.main` → `liba index.sign` → `libb codec.sign` → `libb codec.digest`.
- **Unreachable:** `codec.js` line 18 computes a SHA-1 hash with `crypto.createHash('sha1')`. No call path from the entry point reaches it. The inventory lists only `codec.digest` itself as its call chain.

I couldn't check the call paths against the code myself, so both verdicts are the scanner's. Neither algorithm is a post-quantum concern, since the scanner marks both "not applicable".

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```