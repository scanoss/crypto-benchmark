I found one use of MD5 or SHA-1 in the project's own JavaScript and TypeScript source. It is safe.

- **`tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, lines 10–13:** `crypto.createHash('md5')` hashes the JSON of a challenge to make a Gatsby `contentDigest`. That value is only a change-detection fingerprint, and nothing relies on it for security, so I marked it safe.

The other matches are not uses:
- The `sha-1` module declaration in `client/src/declarations.d.ts` is a type only. I found no call to it.
- The `hmac-sha1` and `diffie-hellman-group14-sha1` strings in `packages/shared/src/config/constants.ts` are configuration values.
- The "SHA-1 Password Cracker" entry in `cert-and-project-map.ts` is a course project title.
- The other `createHash` calls use SHA-256, so they are out of scope.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 13], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```