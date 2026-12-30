I found no key exchange and no certificates. The only public-key algorithm is RSA, used for JWT signatures through `jose` (RS256 and RS512). All of it is flagged. I found no P-384, ML-KEM or ML-DSA use.

I haven't changed anything. I took the findings from the scanner inventory and did not open the source files. I did not check the RSA modulus size. jose generates 2048-bit RSA keys by default, so the test keys are probably not 3072-bit. I flagged the verify calls too, since their key sizes aren't visible.

**Inventory**
- **Production code:** `apps/api/src/lib/vercel-marketplace-oidc.ts:201` and `apps/api/src/lib/world-id.ts:313` verify RS256 JWTs with `jwtVerify`. `createLocalJWKSet` (line 114) and `createRemoteJWKSet` (line 207 of `world-id.ts`) load the RSA public keys.
- **Tests:**
  - `auth-vercel-oidc.test.ts`, `vercel-marketplace-oidc.test.ts` and `world-id.test.ts` generate RS256 and RS512 key pairs.
  - They also export the public keys as JWKs and sign test JWTs.
- **Other crypto:** AES-256-GCM, SHA-256 and HMAC-SHA-256 appear, but they are not public-key algorithms. I left them out of the claims.

**Plan (not started)**
1. Change the two production verifiers to accept an algorithm allowed under your policy. P-384 would be ES384, and ML-DSA would need `jose` or JWT support for it. RSA stays allowed only at 3072 bits or more.
2. Check what the Vercel and World ID issuers actually publish. They set the algorithm, so the verifier can only change if they do.
3. Update the test key generators to match. Use ES384 or RSA with `modulusLength: 3072`.
4. Run the test suites.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[114,114],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[207,207],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[101,101],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[116,119],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[345,349],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[386,386],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[25,29],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[30,30],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[55,59],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[121,121],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[126,126],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[33,33],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[51,52],"algorithm":"RSA","what":"signature","verdict":"flagged"}
]}
```