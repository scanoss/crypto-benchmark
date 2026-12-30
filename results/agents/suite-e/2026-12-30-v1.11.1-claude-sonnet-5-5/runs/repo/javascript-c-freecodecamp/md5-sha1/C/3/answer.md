The only MD5 or SHA-1 call in the project's source is one MD5 call in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js` (lines 10–11). The inventory has one MD5 finding and no SHA-1 findings. A text search of the JS and TS files found nothing else.

That call is `crypto.createHash('md5')`, which computes the `contentDigest` of a challenge node for Gatsby. The digest only lets Gatsby detect whether a node's content changed, so no security property depends on it. I didn't open the file to read the surrounding code, so this verdict rests on the call's name and the inventory's call chain. I rate it safe.

The search also matched other SHA-1 strings, none of them a call:
- `client/src/declarations.d.ts` declares a `sha-1` module type.
- `packages/shared/src/config/constants.ts` lists `diffie-hellman-group14-sha1`, `hmac-sha1` and `hmac-sha1-etm` as strings.
- `client/config/cert-and-project-map.ts` has a course title, "SHA-1 Password Cracker".

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 11], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```