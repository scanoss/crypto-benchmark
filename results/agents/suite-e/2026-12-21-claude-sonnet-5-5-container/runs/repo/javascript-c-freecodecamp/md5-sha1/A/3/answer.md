I found one use of MD5 or SHA-1 in the project's own JavaScript and TypeScript source, and it is a safe, non-cryptographic one.

- **`tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, lines 10–13:** it computes an MD5 hash of the JSON-serialized challenge. The hash becomes the Gatsby node's `contentDigest`, which Gatsby uses to detect changed content. Nothing relies on it for security, so I marked it safe.

Other matches that are not uses:
- `client/src/declarations.d.ts` only declares a type for a `sha-1` module. I found no call to it.
- `packages/shared/src/config/constants.ts` lists SSH algorithm names (`diffie-hellman-group14-sha1`, `hmac-sha1`) as configuration values.
- `client/config/cert-and-project-map.ts` only mentions SHA-1 in a project title.
- The other hash calls I found, in `api/src/utils/drip-campaign.ts` and `api/src/utils/index.ts`, use SHA-256.

My search matched on `md5`, `sha1`, `sha-1`, `createHash`, `subtle.digest` and `createHmac`. A hash call written some other way would not have shown up.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 13], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```