I found one MD5 or SHA-1 use in the project's JavaScript and TypeScript source, and it is safe.

- **MD5, safe:** `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, lines 10–13. It computes an MD5 hash of the JSON-serialized challenge and uses it as the Gatsby node's `contentDigest`. That value is a change-detection fingerprint. Nothing relies on it for security.
- **SHA-1:** I found no SHA-1 calls.
  - `packages/shared/src/config/constants.ts` only lists SHA-1 algorithm names as strings: `diffie-hellman-group14-sha1`, `hmac-sha1` and `hmac-sha1-etm`. Those are configuration values, not uses.
  - `client/src/declarations.d.ts` only declares a type for a `sha-1` module. It is not a call.
  - `client/config/cert-and-project-map.ts` only has the title "SHA-1 Password Cracker", which is a string.
- **Other hashes:** The other `createHash` calls, in `api/src/utils/drip-campaign.ts` and `api/src/utils/index.ts`, use SHA-256. They are outside the question.

My search matched hash-related names, so a call that built the algorithm name dynamically could have been missed.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 13], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```