I found one use of MD5 or SHA-1 in the project's own source, and it is safe. I found no SHA-1 calls.

- **MD5, safe:** `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js` (lines 10–13) hashes each challenge's JSON to make a Gatsby `contentDigest`. Gatsby uses that value to detect content changes. It isn't used for authentication, integrity against an attacker, or signatures, so nothing relies on the hash for security.
- **SHA-1 strings, not uses:** `diffie-hellman-group14-sha1`, `hmac-sha1` and `hmac-sha1-etm` appear in `packages/shared/src/config/constants.ts` (lines 302, 373, 374). They are configuration constants, not calls.
- **`sha-1` module, not a use:** `client/src/declarations.d.ts` declares a type for it. I found no import or call of it in the code.
- **Other hashing:** The other `createHash` calls use SHA-256.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 13], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```