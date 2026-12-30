The only cryptography I could see in the dependencies is one SHA-256 hash, and it is reachable from the entry point.

- **Call path:** `app/index.js` registers the `/fingerprint` route. That route calls `liba.fingerprint` (`liba/index.js`, line 4), which calls `libb.digest`. `libb.digest` runs `crypto.createHash('sha256').update(data).digest()` at `libb/index.js`, line 4.
- **Run output:** `run.txt` contains `200 2cf24dba…9824`. That is the SHA-256 of "hello", so the hash actually ran.
- **Unreachable:** I found no cryptographic use that the application never calls.
- **Not checked:** `node_modules` is not installed, so I could not read Express or its transitive dependencies. I report no uses from them, because I did not see any through a tool. Express may well contain hashing, such as ETag generation, that I did not examine.

```json
{"claims": [{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```