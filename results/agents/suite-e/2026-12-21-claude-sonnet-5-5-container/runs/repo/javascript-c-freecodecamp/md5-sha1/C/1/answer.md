The repository has one use of MD5 or SHA-1, and it is safe. I found no SHA-1 calls.

- **MD5, safe:** `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, lines 10–13. It hashes `JSON.stringify(challenge)` with `crypto.createHash('md5')` and uses the result as Gatsby's `contentDigest`. That value is a change-detection fingerprint for the node, so nothing relies on the hash for security. The scanner also marks this call as unreachable from the application.
- **SHA-1, none:** Three other places mention SHA-1 but don't call it:
  - a type declaration for a `sha-1` module in `client/src/declarations.d.ts`;
  - SSH algorithm name strings in `packages/shared/src/config/constants.ts`;
  - a challenge title in `client/config/cert-and-project-map.ts`.

I searched the JavaScript and TypeScript source for `md5`, `sha1` and `createHash`, and checked the scanner's MD5 and SHA-1 findings. The other `createHash` calls use SHA-256.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 13], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```