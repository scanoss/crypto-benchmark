The repository has one use of MD5 or SHA-1 in its own JavaScript or TypeScript source, and it is safe. It is the `crypto.createHash('md5')` call at `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, lines 10–11. It computes the `contentDigest` for a Gatsby challenge node. Gatsby uses that digest to tell whether a node's content has changed, so it works as a cache or change-detection fingerprint. Nothing there depends on the hash for security, such as authentication, integrity against an attacker, or signatures.

I did not open the file itself. The "safe" verdict rests on the scanner finding, the matched code and the call chain.

I found no SHA-1 calls. The other hits for "sha-1" or "sha1" are not uses:
- A type declaration for a `sha-1` module in `client/src/declarations.d.ts`.
- SSH algorithm-name strings in `packages/shared/src/config/constants.ts`.
- A project title in `client/config/cert-and-project-map.ts`.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 11], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```