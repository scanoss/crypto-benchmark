The inventory lists five uses in the dependencies that fall within your question. All five are MD5 or SHA-1 hashes, and the scanner marks all five unreachable. I did not open the source files, so these verdicts rest on the scanner's reachability flag alone.

The inventory has no RSA, DSA, ECDSA, ECDH, Ed25519 or X25519 findings in any dependency. It also has no Go dependencies at all. Every dependency finding is an npm package, even though you described a Go application whose entry point is `app/cmd/memos`. I could not match these findings to that entry point. They probably come from the web front-end packages.

**MD5**
- `react-dom@19.3.1`, `cjs/react-dom-server.node.development.js`, line 4262: `crypto.createHash("md5")`. Unreachable.
- `react-dom@19.3.1`, `cjs/react-dom-server.node.production.js`, line 3722: the same call. Unreachable.
- `uuid@14.0.3`, `dist-node/md5.js`, line 9: `createHash('md5')`. Unreachable.

**SHA-1**
- `leaflet.markercluster@1.5.3`, `spec/sinon.js`, line 189: `crypto.createHash("sha1")`. Unreachable.
- `uuid@14.0.3`, `dist-node/sha1.js`, line 9: `createHash('sha1')`. Unreachable.

```json
{"claims": [
{"component": "pkg:npm/react-dom@19.3.1", "file": "cjs/react-dom-server.node.development.js", "lines": [4262, 4262], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/react-dom@19.3.1", "file": "cjs/react-dom-server.node.production.js", "lines": [3722, 3722], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/uuid@14.0.3", "file": "dist-node/md5.js", "lines": [9, 9], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/leaflet.markercluster@1.5.3", "file": "spec/sinon.js", "lines": [189, 189], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/uuid@14.0.3", "file": "dist-node/sha1.js", "lines": [9, 9], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```