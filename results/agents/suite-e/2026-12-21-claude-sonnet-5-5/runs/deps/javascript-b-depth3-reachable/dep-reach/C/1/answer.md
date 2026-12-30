The dependencies contain one cryptographic use, and the application's entry point reaches it. No dependency crypto is unreachable.

- **The use:** `cbench-depth3-libc` calls `crypto.createHmac('sha256', KEY).update(data).digest()` at line 6 of `index.js`. This is an HMAC-SHA-256 tag. HMAC-SHA-256 is not a quantum-vulnerable public-key algorithm, so the scanner marks its post-quantum status as not applicable.
- **Call path:** The inventory's call chain is `app index.main`, then `index.run`, then `liba.seal`, `libb.seal`, `libc.mac` and `libc.digest`. I took this chain from the scanner's inventory and did not trace it through the source myself.
- **Coverage check:** I searched all `.js`, `.ts`, `.mjs` and `.cjs` files for other crypto calls, such as `createHash`, `createSign` and `Cipher`. The only matches were that `createHmac` call and its `require('node:crypto')` import. The same code also appears in `libc/index.js`, which looks like the package's source folder. I reported only the installed copy in `app/node_modules`, because that is the copy the application loads.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "reachable"}]}
```