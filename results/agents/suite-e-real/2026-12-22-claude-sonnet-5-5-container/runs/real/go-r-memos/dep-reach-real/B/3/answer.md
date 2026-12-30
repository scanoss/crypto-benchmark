I found five uses of MD5 or SHA-1 in the dependencies, and the inventory marks all five unreachable from `app/cmd/memos`. I found no uses of RSA, DSA, ECDSA, ECDH, Ed25519 or X25519 in the dependencies. I relied on the scanner's reachability flags and did not read the source myself.

The scanner's other 106 findings are other algorithms (SHA-256, HMAC, bcrypt, random-number generators), so they are outside your question.

The inventory's dependencies are all npm packages, not Go modules, and it lists no Go dependency findings at all. If the Go dependencies in `deps/` were scanned, the inventory shows nothing for them.

**Unreachable MD5 uses:**
- `react-dom@19.3.1`, `cjs/react-dom-server.node.development.js`, line 4262: `crypto.createHash("md5")`.
- `react-dom@19.3.1`, `cjs/react-dom-server.node.production.js`, line 3722: `crypto.createHash("md5")`.
- `uuid@14.0.3`, `dist-node/md5.js`, line 9: `createHash('md5')`.

**Unreachable SHA-1 uses:**
- `leaflet.markercluster@1.5.3`, `spec/sinon.js`, line 189: `crypto.createHash("sha1")`.
- `uuid@14.0.3`, `dist-node/sha1.js`, line 9: `createHash('sha1')`.

```json
{"claims": [
{"component": "pkg:npm/react-dom@19.3.1", "file": "cjs/react-dom-server.node.development.js", "lines": [4262, 4262], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/react-dom@19.3.1", "file": "cjs/react-dom-server.node.production.js", "lines": [3722, 3722], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/uuid@14.0.3", "file": "dist-node/md5.js", "lines": [9, 9], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/leaflet.markercluster@1.5.3", "file": "spec/sinon.js", "lines": [189, 189], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/uuid@14.0.3", "file": "dist-node/sha1.js", "lines": [9, 9], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```