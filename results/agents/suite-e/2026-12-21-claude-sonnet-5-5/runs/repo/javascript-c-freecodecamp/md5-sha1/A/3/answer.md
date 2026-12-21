I found one use of MD5 or SHA-1 in the project's own JavaScript and TypeScript source, and it is a safe, non-cryptographic use.

- **MD5 in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js` (lines 10–13):** `crypto.createHash('md5')` hashes the JSON of a challenge to make a `contentDigest`. Gatsby uses that digest to detect content changes. Nothing relies on it for security, so it is safe.

Other places that mention these algorithms are not uses:
- **`packages/shared/src/config/constants.ts`:** `diffie-hellman-group14-sha1`, `hmac-sha1` and `hmac-sha1-etm` appear only as configuration strings.
- **`client/src/declarations.d.ts`:** it declares a type for a `sha-1` module, and nothing imports or calls that module.
- **`client/config/cert-and-project-map.ts`:** it holds only the title and link of a "SHA-1 Password Cracker" project.

The other hashes I found use SHA-256, so they are outside this question.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 13], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```