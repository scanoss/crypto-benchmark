The only MD5 or SHA-1 call I found in the project's own JavaScript and TypeScript is one MD5 call in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, at lines 10–13. It computes `crypto.createHash('md5')` over the JSON of a challenge to make the `contentDigest` for a Gatsby node. That digest is a change-detection fingerprint for build-time content, and nothing relies on it for security, so I marked it safe.

These other matches are not uses:
- `client/src/declarations.d.ts` only declares a type for a `sha-1` module, and I found no code that imports or calls it.
- `packages/shared/src/config/constants.ts` lists `diffie-hellman-group14-sha1`, `hmac-sha1` and `hmac-sha1-etm` as configuration strings.
- `client/config/cert-and-project-map.ts` mentions a "SHA-1 Password Cracker" as a project title.
- The other `createHash` calls, in `api/src/utils/drip-campaign.ts` and `api/src/utils/index.ts`, use SHA-256.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 13], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```