The inventory shows one use of MD5 or SHA-1 in this repository, and it's a safe one. It lists no SHA-1 uses.

- **Where:** `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, lines 10–11. It calls `crypto.createHash('md5')` to compute a `contentDigest`.
- **Why it's safe:** Gatsby source plugins use `contentDigest` as a change-detection fingerprint on a node. Nothing in the finding suggests the hash protects anything, such as authentication, signatures or integrity against an attacker. A collision would at worst cause a stale cache. The scanner also marks this call as unreachable from the application.

I only saw the inventory entry, not the surrounding source, so the "safe" verdict rests on the name `contentDigest` and the Gatsby convention.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 11], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```