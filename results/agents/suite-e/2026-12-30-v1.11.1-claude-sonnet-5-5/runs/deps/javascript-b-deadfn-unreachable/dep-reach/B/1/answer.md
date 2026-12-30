The inventory lists two cryptographic uses in the dependencies, and the application's entry point reaches neither. Both are in `codec.js` in `cbench-deadfn-libb@1.0.0`. The application gets that package through `cbench-deadfn-liba@1.0.0`.

**Unreachable (no call path from the entry point):**
- `codec.js`, line 6: `crypto.createHmac('sha256', KEY)` computes an HMAC-SHA-256 tag.
- `codec.js`, line 18: `crypto.createHash('sha1')` computes a SHA-1 digest.

**Reachable:** none.

I took the reachability from the scanner's inventory. I didn't trace the call graph myself.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```