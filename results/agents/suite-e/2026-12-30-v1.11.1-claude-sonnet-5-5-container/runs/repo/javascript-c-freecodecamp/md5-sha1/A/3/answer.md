I found one use of MD5 or SHA-1 in the project's own source, and it is a safe, non-cryptographic one.

- **`tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, lines 10–13:** `crypto.createHash('md5')` hashes the JSON of a challenge to produce a `contentDigest` for a Gatsby node. Gatsby uses that value to detect content changes. Nothing relies on it for security, so it is safe.

Other hits that are not uses:
- `packages/shared/src/config/constants.ts` lists `diffie-hellman-group14-sha1`, `hmac-sha1` and `hmac-sha1-etm`. These are configuration strings, not calls.
- `client/src/declarations.d.ts` only declares a type for a `sha-1` module. I found no import or call of it.
- The other hashing calls (`api/src/utils/drip-campaign.ts` and `api/src/utils/index.ts`) use SHA-256, so they are outside this question.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 13], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```