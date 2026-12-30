I found one use of MD5 or SHA-1 in the repository's source, and it is a safe, non-cryptographic one.

- **MD5 in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js` (lines 10–13):** it hashes the JSON of a challenge to make a `contentDigest` for a Gatsby node. That value only detects content changes, so nothing relies on it for security. I marked it safe.
- **SHA-1 strings in `packages/shared/src/config/constants.ts` (lines 302, 373 and 374):** these are only names in configuration lists (`diffie-hellman-group14-sha1`, `hmac-sha1`, `hmac-sha1-etm`), not calls. I did not report them.
- **SHA-1 in `client/src/declarations.d.ts`:** this is only a type declaration for a `sha-1` module. I found no call to it.
- **Unsafe uses:** none. The other hashes I found are SHA-256 (`api/src/utils/drip-campaign.ts` and `api/src/utils/index.ts`), which are outside this question.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 13], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```