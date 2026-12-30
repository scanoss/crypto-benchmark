I found one use of MD5 or SHA-1 in the project's own JavaScript and TypeScript source, and it is safe.

- **Where:** `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, lines 10–13. It calls `crypto.createHash('md5')` on the JSON of a challenge to make a `contentDigest` for a Gatsby node. That digest only detects content changes, so nothing relies on it for security.

Other matches are not uses:
- `client/src/declarations.d.ts` declares a type for a `sha-1` module. Nothing imports or calls it.
- `packages/shared/src/config/constants.ts` lists `diffie-hellman-group14-sha1` and `hmac-sha1` as strings in a config list. They are not calls.
- `client/config/cert-and-project-map.ts` only has a course title, "SHA-1 Password Cracker".
- `api/src/utils/drip-campaign.ts` and `api/src/utils/index.ts` hash with SHA-256, which is out of scope.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 13], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```