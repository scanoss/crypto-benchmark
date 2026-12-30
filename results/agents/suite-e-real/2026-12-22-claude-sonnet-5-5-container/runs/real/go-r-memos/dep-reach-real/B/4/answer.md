In this application's dependencies, the inventory shows five uses of MD5 or SHA-1. The entry point reaches none of them. It shows no uses of RSA, DSA, ECDSA, ECDH, Ed25519 or X25519.

I only queried the inventory. I did not read the dependency source or check the reachability myself. The verdicts below are the scanner's.

The dependencies it lists are npm packages, not Go modules. I found no Go dependency findings under `deps/`, so I can say nothing about Go dependencies beyond that.

All five uses call `crypto.createHash` from `node:crypto`. The scanner marks each one unreachable from `app/cmd/memos`:

- **MD5:**
  - `react-dom@19.3.1`, `cjs/react-dom-server.node.development.js` line 4262.
  - `react-dom@19.3.1`, `cjs/react-dom-server.node.production.js` line 3722.
  - `uuid@14.0.3`, `dist-node/md5.js` line 9.
- **SHA-1:**
  - `leaflet.markercluster@1.5.3`, `spec/sinon.js` line 189. This is a test spec file.
  - `uuid@14.0.3`, `dist-node/sha1.js` line 9.

```json
{"claims": [
{"component": "pkg:npm/react-dom@19.3.1", "file": "cjs/react-dom-server.node.development.js", "lines": [4262, 4262], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/react-dom@19.3.1", "file": "cjs/react-dom-server.node.production.js", "lines": [3722, 3722], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/uuid@14.0.3", "file": "dist-node/md5.js", "lines": [9, 9], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/leaflet.markercluster@1.5.3", "file": "spec/sinon.js", "lines": [189, 189], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/uuid@14.0.3", "file": "dist-node/sha1.js", "lines": [9, 9], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```