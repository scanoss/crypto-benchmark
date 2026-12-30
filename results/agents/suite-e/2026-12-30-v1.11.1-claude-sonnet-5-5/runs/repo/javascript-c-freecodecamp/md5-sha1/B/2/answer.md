The inventory shows one use of MD5 or SHA-1 in this repository, and it is a safe one. There are no SHA-1 findings. I relied on the inventory finding and did not open the source file.

The use is in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, lines 10–11. It calls `crypto.createHash('md5')` to compute a `contentDigest` for a Gatsby challenge node. Gatsby uses that digest to detect whether a node's content has changed, so it works as a cache key. Nothing there involves authentication, signatures or integrity against an attacker. I rated it safe.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 11], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```