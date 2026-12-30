The only MD5 or SHA-1 call in the project's JavaScript and TypeScript source is an MD5 hash in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, lines 10–13. It is a safe, non-cryptographic use. It computes a content digest of the JSON-serialized challenge, which Gatsby uses as a change-detection fingerprint for the node. Nothing there depends on the hash for security.

Other places that mention these algorithms are not uses:
- `client/src/declarations.d.ts` only declares a type for a `sha-1` module, and nothing in the source calls it.
- `packages/shared/src/config/constants.ts` only lists SSH algorithm names such as `hmac-sha1` and `diffie-hellman-group14-sha1`, which are configuration values.
- `client/config/cert-and-project-map.ts` only has the title of a course project, "SHA-1 Password Cracker".

The other hashes I found (`drip-campaign.ts` and `api/src/utils/index.ts`) use SHA-256, so they are outside this question.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 13], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```