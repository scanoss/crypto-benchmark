The repository has one use of MD5 and none of SHA-1.

**MD5:** `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, lines 10–13. It calls `crypto.createHash('md5')` over the JSON of a challenge to make a `contentDigest` for a Gatsby node. That digest is only a change-detection fingerprint for the build cache, and nothing relies on it for security, so I rate it safe.

**SHA-1:** I found no call that computes it. A text search for "sha1" and "sha-1" matched only four non-call places:
- a type declaration for a `sha-1` module in `client/src/declarations.d.ts`
- a project title string in `client/config/cert-and-project-map.ts`
- SSH algorithm-name constants in `packages/shared/src/config/constants.ts`

None of these perform a hash, so I left them out.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 13], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```