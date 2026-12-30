I found one use of MD5 or SHA-1 in the project's JavaScript and TypeScript source, and it is safe. I found no direct SHA-1 calls.

**MD5 (safe):** `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, lines 10–13. It hashes the JSON of a challenge to make Gatsby's `contentDigest`. Gatsby uses that value only to detect when a node's content has changed. Nothing there depends on the hash for authentication, integrity against an attacker, or signatures, so collision weakness doesn't matter.

**SHA-1 (not a use):** these matches are not calls.
- `packages/shared/src/config/constants.ts` lists `diffie-hellman-group14-sha1`, `hmac-sha1` and `hmac-sha1-etm`. These are configuration strings, not calls.
- `client/src/declarations.d.ts` declares a `sha-1` module type, which is a type declaration.
- `client/config/cert-and-project-map.ts` has the title "SHA-1 Password Cracker", which is a course project name.

I searched for `md5`, `sha1`, `sha-1` and `createHash`, and the scanner inventory agreed. The other `createHash` calls use SHA-256.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 13], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```