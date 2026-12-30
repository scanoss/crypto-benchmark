The inventory shows one use of MD5 or SHA-1 in the project's own code. It is an MD5 call in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, on lines 10–11. A search for SHA-1 returned no findings.

The call is `crypto.createHash('md5')`, and it builds a `contentDigest` for a Gatsby node. That digest is a content fingerprint that Gatsby uses to detect changes. Nothing relies on it for security, such as authentication, integrity against an attacker, or signatures. I rate it safe. I judged this from the finding's code snippet and its call chain, and I did not open the source file itself.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 11], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```