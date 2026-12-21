I found two cryptographic uses in the dependencies. Both are in `cbench-deadfn-libb`, which the application reaches through `cbench-deadfn-liba`. The application's own code makes no cryptographic calls. A text search of the sources found no other uses.

- **Reachable:** HMAC-SHA-256 at `codec.js` line 6 (`crypto.createHmac('sha256', KEY)`). The call path is `app/index.js` main, then `liba.sign`, then `codec.sign`. The scanner's chain also lists `codec.digest`, which doesn't match the source.
- **Unreachable:** SHA-1 at `codec.js` line 18 (`crypto.createHash('sha1')`). No call path from the entry point runs it. The scanner traces no chain to it from the application. The file's only other export is `checksum`, which `liba` also re-exports. I didn't check whether `checksum` calls it.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```