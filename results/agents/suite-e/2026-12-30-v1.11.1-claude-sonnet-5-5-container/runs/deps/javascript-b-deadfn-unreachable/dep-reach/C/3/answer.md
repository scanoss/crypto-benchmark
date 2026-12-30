The application calls only `liba.checksum`, which is a plain XOR loop with no cryptography. `liba.sign` is never called, so both cryptographic uses are unreachable.

I read `app/index.js`, `liba` and `libb/codec.js`. The inventory lists two uses, both in `cbench-deadfn-libb@1.0.0`, in `codec.js`:

- **Lines 5–7, `sign` (HMAC-SHA-256):** `crypto.createHmac('sha256', KEY)` on line 6 is reached only through `liba.sign`, and the application never calls that.
- **Lines 17–19, `legacyDigest` (SHA-1):** `crypto.createHash('sha1')` on line 18 is not called by `liba` or by the application.

I traced the call paths by reading the source, not with a call-graph tool. I did not read the `liba` copy in `node_modules`; the `liba` source I read is the one in the project's `liba` folder.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```