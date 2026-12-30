I found one use of MD5 or SHA-1 in the project's own source, and it is safe. It is in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, lines 10–13. There, `crypto.createHash('md5')` hashes the JSON of a challenge to make a `contentDigest` for a Gatsby node. That digest only detects changes to content, so nothing relies on it for security.

Nothing else qualifies:
- `client/src/declarations.d.ts` only declares a type for a `sha-1` module. I found no call to it.
- `packages/shared/src/config/constants.ts` lists `diffie-hellman-group14-sha1` and `hmac-sha1` as strings, which are configuration values rather than calls.
- `client/config/cert-and-project-map.ts` mentions SHA-1 only in the title of a course project.
- The other hashing calls I found use SHA-256.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 13], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```