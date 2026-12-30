I found two cryptographic uses in the dependencies. Both are in `cbench-deadfn-libb@1.0.0`, which the application pulls in through `cbench-deadfn-liba@1.0.0`. The scanner marks both as unreachable, so no call path from the entry point runs them. I did not trace the call graph myself. The verdicts are the scanner's reachability results.

- **Unreachable:** `codec.js`, line 6, HMAC-SHA-256 via `crypto.createHmac`.
- **Unreachable:** `codec.js`, line 18, SHA-1 via `crypto.createHash`.

The application reaches none of the cryptography in its dependencies.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```