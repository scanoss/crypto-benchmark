The inventory shows one use of MD5 and none of SHA-1. That one use is safe.

- **Where:** `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, lines 10–11. It calls `crypto.createHash('md5')` to build a `contentDigest`.
- **Why it's safe:** Gatsby uses a `contentDigest` to detect whether a node's content changed, so it works as a cache key. Nothing there relies on the hash for security, such as authentication, integrity against an attacker, or signatures. I judged this from the variable name and the call; I did not see how the digest is used afterwards.
- **Reachability:** the scanner marks the call unreachable.
- **SHA-1:** the search for SHA-1 returned no findings.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 11], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```