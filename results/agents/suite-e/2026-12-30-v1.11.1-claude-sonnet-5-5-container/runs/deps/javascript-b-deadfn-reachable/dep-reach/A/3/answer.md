The application's entry point is `app/index.js`. It calls `liba.sign`, which calls `codec.sign` in `cbench-deadfn-libb`. That function computes an HMAC-SHA-256, so it is reachable.

`cbench-deadfn-libb` has a second cryptographic call, a SHA-1 hash in `legacyDigest`. Nothing calls that function. `liba` exports only `sign` and `checksum`, and `checksum` is the only other function the app could reach. So the SHA-1 call is unreachable.

`cbench-deadfn-liba` has no cryptographic calls of its own. I checked the installed copies in `app/node_modules`, and `libb`'s `codec.js` is identical to the copy in the `libb` source folder.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [4, 4], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [17, 17], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```