The inventory has one cryptographic use inside a dependency, and the scanner marks it unreachable. I took that from the scanner's reachability field. I did not trace the call path from the entry point myself, because my tools only show the inventory.

- **Unreachable:** `index.js` line 6 in `cbench-depth3-libc@1.0.0` computes an HMAC-SHA-256 tag with `crypto.createHmac('sha256', KEY)`. The dependency chain is `liba` → `libb` → `libc`. The scanner finds no call path from the application's entry point into this function.
- **Reachable:** none. The inventory lists no other dependency cryptography.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```