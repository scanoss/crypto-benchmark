I found no public-key cryptography in the project's JavaScript or TypeScript source. I searched for key exchange, asymmetric signatures, certificates, TLS, SSH, and RSA, EC, Ed25519 and X25519 APIs. I didn't open the files, so each claim covers only the line the search matched. A few calls span several lines, and I recorded their first line only.

**What the search found**
- **JWT signing and verifying (`jsonwebtoken`):** These calls pass a shared secret (`JWT_SECRET`), so they are HMAC. HMAC is symmetric, so I marked them "allowed". They are in these files:
  - `api/src/utils/tokens.ts`
  - `api/src/plugins/auth.ts`
  - `api/src/routes/protected/user.ts`
  - `api/src/routes/protected/challenge.ts`
  - `api/src/exam-environment/routes/exam-environment.ts`
  - `api/src/utils/redirection.ts`
- **Cookie signing (`fastifyCookie.sign`):** This is also a keyed HMAC. It is in `api/src/plugins/cookies.ts`.
- **Hashes:** SHA-256 is used in `api/src/utils/drip-campaign.ts` and `api/src/utils/index.ts`. MD5 is used in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`. They aren't public-key operations, so nothing is flagged. The MD5 call is a weak hash that you may want to replace later.
- **Test files:** The tests also call `jwt.sign` and `jwt.verify` with HMAC. I left them out of the claims, so the list covers production code only.

**Plan (nothing changed yet)**
1. Nothing needs replacing for the post-quantum migration, because the project has no RSA, ECDSA, Ed25519, DH or X25519 calls.
2. Keep HMAC-SHA-256 for JWTs and cookies, and use secrets of at least 256 bits.
3. Replace MD5 with SHA-256 if the hash isn't a legacy-compatibility requirement.
4. Check the deployment and TLS configuration outside this source, since TLS is not set up in the JavaScript or TypeScript code.

```json
{"claims": [
{"component": "", "file": "api/src/utils/tokens.ts", "lines": [13, 13], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [48, 48], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [93, 93], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [153, 153], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.ts", "lines": [762, 762], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.ts", "lines": [1011, 1011], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/challenge.ts", "lines": [1036, 1036], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/exam-environment/routes/exam-environment.ts", "lines": [143, 143], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/redirection.ts", "lines": [25, 25], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/cookies.ts", "lines": [27, 27], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/drip-campaign.ts", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/index.ts", "lines": [30, 30], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [11, 11], "algorithm": "MD5", "what": "hash", "verdict": "allowed"}
]}
```