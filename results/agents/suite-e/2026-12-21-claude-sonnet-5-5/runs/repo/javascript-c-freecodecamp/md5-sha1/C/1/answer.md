I found one use of MD5 or SHA-1 in the project's JavaScript and TypeScript source, and it is safe. I found no SHA-1 calls.

- **MD5, safe:** `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js` (lines 10–13) hashes the JSON of a challenge with `crypto.createHash('md5')`. The result is the Gatsby node's `contentDigest`, which is a change-detection fingerprint. Nothing authenticates, signs or secures anything with it, so a collision would not be a security problem. The inventory also marks this finding as unreachable.
- **SHA-1, none:** The only SHA-1 hits are not calls. They are a `sha-1` module type declaration in `client/src/declarations.d.ts`, a challenge title in `client/config/cert-and-project-map.ts`, and SSH algorithm name strings in `packages/shared/src/config/constants.ts`.

The other `createHash` calls, in `api/src/utils/drip-campaign.ts` and `api/src/utils/index.ts`, use SHA-256, so they are out of scope.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 13], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```