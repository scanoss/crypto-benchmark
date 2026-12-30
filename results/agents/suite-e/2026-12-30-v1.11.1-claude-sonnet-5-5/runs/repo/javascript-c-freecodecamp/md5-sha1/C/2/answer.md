The only MD5 or SHA-1 use in the project's own source is one MD5 call in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js` (lines 10-11). I judge it safe. It is `crypto.createHash('md5')`, and the variable it feeds is named `contentDigest`. That is the content digest Gatsby uses to detect changed nodes. Nothing there signs, authenticates or verifies anything against an attacker, so no security property depends on it. I did not open the file to confirm what the digest is used for.

- **SHA-1:** The inventory has no SHA-1 findings, and a text search of the JS/TS source found no SHA-1 calls.
- **SHA-1 mentions that are not uses:** The search did match three places where SHA-1 only appears as a string or a type, so I left them out. `client/src/declarations.d.ts` declares a type for a `sha-1` module. `packages/shared/src/config/constants.ts` lists `diffie-hellman-group14-sha1`, `hmac-sha1` and `hmac-sha1-etm` as strings. `client/config/cert-and-project-map.ts` has the title of a course project.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 11], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```