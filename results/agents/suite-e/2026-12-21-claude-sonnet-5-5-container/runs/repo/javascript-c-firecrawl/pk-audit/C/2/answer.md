**Findings.** The project's public-key use is all RSA through `jose`. Every use is RS256 or RS512, and `generateKeyPair` is called without a modulus length. `jose` defaults to 2048 bits, so the key size is below RSA-3072. I did not open the source files to confirm this. It comes from the inventory only. I found no key exchange, no certificates, no P-384, no ML-KEM and no ML-DSA. The `node:crypto` calls (AES-256-GCM, HMAC-SHA-256, SHA-256) are symmetric or hash operations, so they are outside this public-key flagging.

**Flagged:** every RSA use below.
- Production code only verifies RS256 tokens: Vercel OIDC in `vercel-marketplace-oidc.ts` and World ID in `world-id.ts`.
- All the key generation and signing is in tests.
- I left out the `createLocalJWKSet` and `createRemoteJWKSet` calls (public-key material loading). The `SignJWT` lines have no algorithm of their own, so I marked them "unknown" and flagged them. They sign with the RSA keys generated in the same tests.

**Plan** (nothing has been changed):
1. Decide on the replacement. Today JWT has no standard ML-DSA `alg`, so for production verification the choice is between ES384 (P-384) and RS384 or PS384 with a 3072-bit key. Vercel and World ID control the issuing keys, so a change depends on what they support.
2. Change the allowed `algorithms` lists in `vercel-marketplace-oidc.ts:201` and `world-id.ts:313` only when the issuers offer a permitted algorithm. Until then, record these as accepted external dependencies.
3. Update the tests to generate ES384 keys, or RSA with `modulusLength: 3072`, and fix the `alg` fields to match.
4. Re-run the inventory and track ML-DSA support in `jose` for later.

```json
{"claims": [
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[101,101],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[116,119],"algorithm":"unknown","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[345,349],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[386,386],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[25,29],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[30,30],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[55,59],"algorithm":"unknown","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[121,121],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[126,126],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[33,33],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[51,52],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"flagged"}
]}
```