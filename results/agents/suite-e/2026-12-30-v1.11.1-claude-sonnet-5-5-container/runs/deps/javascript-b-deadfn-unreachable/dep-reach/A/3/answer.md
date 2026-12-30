Both cryptographic calls are in `cbench-deadfn-libb`, in `codec.js`. The application's entry point, `app/index.js`, reaches neither of them.

The entry point calls only `liba.checksum`. That function calls `codec.checksum` in libb, which is a plain XOR loop with no cryptography. So the two uses below are unreachable.

- **HMAC-SHA256 (line 4):** `codec.sign` calls `crypto.createHmac('sha256', KEY)`. It is exported from libb and wrapped by `liba.sign`, but nothing in the application calls it.
- **SHA-1 (line 17):** `legacyDigest` calls `crypto.createHash('sha1')`. It is exported but nothing calls it.

I found no other dependencies and no other cryptographic calls in them. I read the installed copies under `app/node_modules`, and didn't run the application.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [4, 4], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [17, 17], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```

I set the line numbers to the call lines inside `codec.js`. The numbered listing I read was a concatenation of several files, so I counted lines within `codec.js` itself.