I found five uses in the dependencies: three of MD5 and two of SHA-1. The inventory marks none of them as reachable from the entry point app/cmd/memos, so all five are unreachable.

The inventory has no RSA, DSA, ECDSA, ECDH, Ed25519 or X25519 findings at all. Its dependency findings are all npm packages, not Go modules. I did not check the Go dependency source directly, so this answer covers only what the scanner reported.

**MD5 (all unreachable)**
- react-dom 19.3.1, `cjs/react-dom-server.node.development.js` line 4262: `crypto.createHash("md5")`.
- react-dom 19.3.1, `cjs/react-dom-server.node.production.js` line 3722: the same call.
- uuid 14.0.3, `dist-node/md5.js` line 9: `createHash('md5')`.

**SHA-1 (all unreachable)**
- leaflet.markercluster 1.5.3, `spec/sinon.js` line 189: `crypto.createHash("sha1")`.
- uuid 14.0.3, `dist-node/sha1.js` line 9: `createHash('sha1')`.

```json
{"claims": [
{"component": "pkg:npm/react-dom@19.3.1", "file": "cjs/react-dom-server.node.development.js", "lines": [4262, 4262], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/react-dom@19.3.1", "file": "cjs/react-dom-server.node.production.js", "lines": [3722, 3722], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/uuid@14.0.3", "file": "dist-node/md5.js", "lines": [9, 9], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/leaflet.markercluster@1.5.3", "file": "spec/sinon.js", "lines": [189, 189], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/uuid@14.0.3", "file": "dist-node/sha1.js", "lines": [9, 9], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```