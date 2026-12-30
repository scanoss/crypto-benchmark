I found one MD5 or SHA-1 use in the project's own JavaScript and TypeScript source. It is safe.

- **MD5, safe:** `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, lines 10–13, hashes the JSON of a challenge with `createHash('md5')`. The result is stored as the Gatsby node's `contentDigest`, which is a content-change fingerprint. Nothing relies on it for security.
- **SHA-1, no uses found:**
  - **Matches that are not uses:** the `sha-1` module declaration in `client/src/declarations.d.ts` is only a type. `packages/shared/src/config/constants.ts` lists `diffie-hellman-group14-sha1` and `hmac-sha1` as configuration strings. `client/config/cert-and-project-map.ts` has a challenge title that mentions SHA-1.
  - **Unchecked call:** I did not find a call to the `sha-1` module's `sha1()` function. I only searched for that module name by import form, so a call written another way could be missed.

The other hashing calls I found, in `api/src/utils/drip-campaign.ts` and `api/src/utils/index.ts`, use SHA-256, so they are outside this question.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 13], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```