The repository has one use of MD5 or SHA-1, and it is a safe, non-cryptographic one. I found no SHA-1 calls.

- **MD5:** `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, lines 10–11, calls `crypto.createHash('md5')`. It hashes the JSON of a challenge to produce the `contentDigest` field on a Gatsby node. Gatsby uses that value to detect content changes. Nothing there relies on the hash for security, so I marked it safe.
- **SHA-1:** the inventory reports no SHA-1 findings. A text search for `md5` and `sha-1` in the JS/TS files turned up only non-call mentions, which are not uses:
  - a course title in `client/config/cert-and-project-map.ts`
  - a type declaration for the `sha-1` module in `client/src/declarations.d.ts`
  - SSH algorithm name strings in `packages/shared/src/config/constants.ts`

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 11], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```