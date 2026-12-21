I found only RSA signatures and RSA key material, so every public-key use is flagged. I found no key exchange and no certificates. Everything comes from the scanner inventory (302 findings). I didn't open the source files myself.

**Flagged: RSA (RS256 and RS512 via `jose`)**
- **Production code:**
  - `apps/api/src/lib/vercel-marketplace-oidc.ts:201-206` verifies Vercel OIDC tokens with RS256.
  - `apps/api/src/lib/world-id.ts:313-318` verifies World ID ID tokens with RS256.
- **Tests:** the test files generate RSA key pairs, export public keys as JWKs and sign JWTs. They are `auth-vercel-oidc.test.ts`, `vercel-marketplace-oidc.test.ts` and `world-id.test.ts`.
- **Key size:** the scanner doesn't report the RSA key size. `jose` normally defaults to 2048 bits, which is below RSA-3072, so these would be flagged on size alone. I didn't confirm the default.
- **Remote key sets:** the `createLocalJWKSet` and `createRemoteJWKSet` calls (`vercel-marketplace-oidc.ts:114`, `world-id.ts:207`) load public keys. They don't fix an algorithm, so I left them out of the claims.
- **`SignJWT` constructors:** I left out `SignJWT` calls that don't name an algorithm (`auth-vercel-oidc.test.ts:116`, `vercel-marketplace-oidc.test.ts:55` and `world-id.test.ts:51`). The algorithm is set on the neighbouring lines I did claim, such as `world-id.test.ts:52` and the `sign({ alg: "RS512" ... })` calls.

**Not public-key, so not claimed:** AES-256-GCM, AES-128-CBC and AES-128-ECB, SHA-256 and SHA-1 hashing, HMAC-SHA-256, and random number generation. SHA-1 and AES-ECB are weak, but they are outside this question.

**Plan (nothing changed yet)**
1. **Production verification:** the two `jwtVerify` calls follow what the external issuers (Vercel and World ID) sign with. They can't move to ML-DSA until those issuers support it. Meanwhile, require RSA keys of 3072 bits or more where the issuer allows it, or accept the risk and record it. Keep the algorithm list explicit so a post-quantum algorithm can be added later.
2. **Tests:** change `generateKeyPair("RS256")` and `generateKeyPair("RS512")` to 3072-bit keys with `modulusLength: 3072`. This is the minimum change that makes the tests match policy. Move them to ML-DSA once `jose` supports it.
3. **Re-check:** run the inventory scan again, and look for any key exchange or certificate use the scanner missed.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[101,101],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[345,349],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[386,386],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[25,29],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[30,30],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[121,121],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[126,126],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[33,33],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[52,52],"algorithm":"RSA","what":"signature","verdict":"flagged"}
]}
```