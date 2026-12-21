I found no key exchange and no certificates in this repository. Every public-key use is an RSA JWT signature, signature check or key operation made through `jose`, and I flagged all of them. I made no changes.

**Inventory**
- **Key exchange:** none found.
- **Certificates:** none found.
- **Signatures:** RS256 and RS512 only. These are RSASSA-PKCS1-v1_5 with SHA-256 or SHA-512.
- **Production code:** two RS256 verifications use `jwtVerify`.
  - `apps/api/src/lib/vercel-marketplace-oidc.ts` lines 201-206.
  - `apps/api/src/lib/world-id.ts` lines 313-318.
- **Public-key handling:** JWKS sets are built at `vercel-marketplace-oidc.ts` line 114 and `world-id.ts` line 207.
- **Tests:** the test files generate RS256 and RS512 key pairs, export them as JWKs and sign tokens with them.
- **Not public-key crypto:** AES-256-GCM, SHA-256 and HMAC uses are also in the repository. They are outside this question and I did not list them as claims.

**Flags**
- **RSA:** nothing in the code or the scanner output fixes a 3072-bit modulus. The `jose` `generateKeyPair("RS256")` calls don't set `modulusLength`, so I can't show RSA-3072. All RSA uses are flagged.
- **Allowed:** nothing here uses P-384, ML-KEM or ML-DSA, so I marked no claim as allowed.
- **Calls with no algorithm of their own:** the `SignJWT` and JWKS calls don't name an algorithm. I marked them "unknown" and flagged them because they belong to the RSA flows.
- **Shared lines:** the scanner reports `generateKeyPair` and `exportJWK` lines as both a signature and a key. I listed each line once.

**Plan (nothing executed yet)**
1. Decide on a target: ML-DSA, or ES384 on P-384 if JWT-library support matters. The Vercel and World ID issuers choose the algorithm for the production verifiers. Those two RS256 checks can only change once the issuers do.
2. Add an algorithm allowlist to the two `jwtVerify` calls so they accept the issuer's new algorithm as well as RS256.
3. Change the test fixtures from RS256 and RS512 to the target algorithm. Keep a small RS256 set to cover the legacy path.
4. Re-run the tests and the crypto scan.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[114,114],"algorithm":"unknown","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[207,207],"algorithm":"unknown","what":"key","verdict":"flagged"},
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
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[51,52],"algorithm":"RSA","what":"signature","verdict":"flagged"}
]}
```