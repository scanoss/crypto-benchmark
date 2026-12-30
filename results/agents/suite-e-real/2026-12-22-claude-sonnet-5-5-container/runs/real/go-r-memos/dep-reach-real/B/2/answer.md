The inventory lists five uses in the dependencies that match your question. All five are MD5 or SHA-1, and none is reachable from the entry point `app/cmd/memos`. It shows no RSA, DSA, ECDSA, ECDH, Ed25519 or X25519 use in any dependency.

The inventory covers only npm packages. It has no Go dependency findings. I didn't look at the Go dependency source under `deps/`, so a Go dependency could still contain uses it missed. The scanner marks all five findings unreachable. I took that from the inventory and didn't trace call paths myself.

Unreachable uses:
- **MD5**, `pkg:npm/react-dom@19.3.1`: `cjs/react-dom-server.node.development.js` line 4262, `crypto.createHash("md5")`.
- **MD5**, `pkg:npm/react-dom@19.3.1`: `cjs/react-dom-server.node.production.js` line 3722, `crypto.createHash("md5")`.
- **MD5**, `pkg:npm/uuid@14.0.3`: `dist-node/md5.js` line 9, `createHash('md5')`.
- **SHA-1**, `pkg:npm/leaflet.markercluster@1.5.3`: `spec/sinon.js` line 189, `crypto.createHash("sha1")`.
- **SHA-1**, `pkg:npm/uuid@14.0.3`: `dist-node/sha1.js` line 9, `createHash('sha1')`.

```json
{"claims": [
{"component": "pkg:npm/react-dom@19.3.1", "file": "cjs/react-dom-server.node.development.js", "lines": [4262, 4262], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/react-dom@19.3.1", "file": "cjs/react-dom-server.node.production.js", "lines": [3722, 3722], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/uuid@14.0.3", "file": "dist-node/md5.js", "lines": [9, 9], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/leaflet.markercluster@1.5.3", "file": "spec/sinon.js", "lines": [189, 189], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/uuid@14.0.3", "file": "dist-node/sha1.js", "lines": [9, 9], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```