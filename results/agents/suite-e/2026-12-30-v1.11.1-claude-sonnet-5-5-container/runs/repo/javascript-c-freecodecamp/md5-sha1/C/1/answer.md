I found one use of MD5 or SHA-1 in the project's own code, and it is safe. I found no SHA-1 calls.

- **MD5:** `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js` (lines 10–11) calls `crypto.createHash('md5')`. It computes the `contentDigest` for a Gatsby challenge node. Gatsby uses that value to detect when node content has changed. Nothing relies on it for security, so I marked it safe. I did not open the file, so this rests on the call's name and its call chain (`createChallengeNode`, `digest`).
- **SHA-1:** The inventory has no SHA-1 findings, and a grep found no SHA-1 calls. The only SHA-1 matches are non-calls, so I did not report them:
  - a type declaration for a `sha-1` module in `client/src/declarations.d.ts`;
  - SSH algorithm name strings in `packages/shared/src/config/constants.ts`;
  - a challenge title in `client/config/cert-and-project-map.ts`.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 11], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```