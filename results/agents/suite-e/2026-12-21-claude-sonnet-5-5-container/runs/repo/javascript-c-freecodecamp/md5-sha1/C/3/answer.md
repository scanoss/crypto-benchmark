There is one use of MD5 or SHA-1 in the project's JavaScript and TypeScript source, and it is safe. It is in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, lines 10–13. It computes an MD5 digest of the JSON-serialized challenge. The digest is used as Gatsby's `internal.contentDigest`, a change-detection fingerprint for the node. Nothing relies on it for security, such as authentication, integrity against an attacker, or signatures.

I found no SHA-1 calls. The other SHA-1 mentions are not uses:
- `packages/shared/src/config/constants.ts` lists the SSH algorithm names `diffie-hellman-group14-sha1`, `hmac-sha1` and `hmac-sha1-etm`. These are configuration values.
- `client/src/declarations.d.ts` has a type declaration for the `sha-1` module.
- `client/config/cert-and-project-map.ts` has the title of a course project, "SHA-1 Password Cracker".

The other `createHash` calls in `api/src/utils/drip-campaign.ts` and `api/src/utils/index.ts` use SHA-256, so they are out of scope.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 13], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```