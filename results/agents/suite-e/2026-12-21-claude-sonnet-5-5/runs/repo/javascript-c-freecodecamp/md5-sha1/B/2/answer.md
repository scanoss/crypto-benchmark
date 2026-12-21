The inventory shows one use of MD5 or SHA-1 in the project, and it is a safe, non-cryptographic one. I found no SHA-1 uses.

The use is in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, lines 10–11. It calls `crypto.createHash('md5')` to build a `contentDigest`. Gatsby uses that field as a content fingerprint to detect when a node has changed. Nothing there relies on the hash for security, such as signing, authentication or integrity against an attacker. The inventory also marks the call unreachable. I did not open the source file, so "safe" rests on the call's name and context.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 11], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```