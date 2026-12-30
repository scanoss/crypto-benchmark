The inventory shows one use of MD5 or SHA-1 in this repository. It is an MD5 call, and I found no SHA-1 uses. I didn't open the source file. I judged the verdict from the scanner's match and call chain.

The MD5 call is in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, lines 10–11. It uses `crypto.createHash('md5')` to compute a `contentDigest` for a Gatsby challenge node. Gatsby uses that value to detect whether a node's content has changed, so it works as a cache or change-detection fingerprint. Nothing signs, authenticates or verifies against it, so I rated it safe.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 11], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```