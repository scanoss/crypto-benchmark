The repository has one use of MD5 or SHA-1 in its own JavaScript or TypeScript source, and it is a safe, non-cryptographic one. I found it with the crypto inventory and a text search for "md5", "sha1" and "sha-1" over the source files.

**MD5 in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`, lines 10–13.** `crypto.createHash('md5')` hashes `JSON.stringify(challenge)`. The result is stored as `contentDigest` on a Gatsby node, which is a change-detection fingerprint for the build cache. Nothing relies on it for security, so the verdict is safe.

The other matches are not uses:
- **`client/config/cert-and-project-map.ts`:** a course project title, "SHA-1 Password Cracker".
- **`client/src/declarations.d.ts`:** a type declaration for a `sha-1` module.
- **`packages/shared/src/config/constants.ts`:** strings such as `diffie-hellman-group14-sha1` and `hmac-sha1`, which are configuration values.

I did not read the call sites that use the `sha-1` module, if any exist. The search found no `sha-1` call in the project's source.

```json
{"claims": [{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 13], "algorithm": "MD5", "what": "hash", "verdict": "safe"}]}
```