I found no P-384, ML-KEM or ML-DSA use in this project, and no key exchange or certificate handling. Every public-key use is RSA through `jose`: RS256 and RS512 signing and verification, and the keys behind them. All of it is flagged. No source or config file was opened, so every claim comes from the scanner's inventory entries.

**Inventory**
- **Key exchange:** none found.
- **Certificates:** none found.
- **Signatures, production code:** `jwtVerify` is restricted to RS256 in `apps/api/src/lib/vercel-marketplace-oidc.ts` (lines 201-206) and `apps/api/src/lib/world-id.ts` (lines 313-318).
- **Signatures and keys, test code:** three test files generate RS256 and RS512 keys, export them as JWKs and sign JWTs. They are `auth-vercel-oidc.test.ts`, `vercel-marketplace-oidc.test.ts` and `world-id.test.ts`.
- **Key size:** the scanner doesn't show an RSA modulus size for any of these calls. I flagged them because nothing shows 3072 bits. As far as I recall, `jose` `generateKeyPair` defaults to 2048 bits, but I haven't confirmed that in this project.
- **Not in scope:** the symmetric and hash uses (AES-256-GCM, HMAC-SHA-256, SHA-256) aren't public-key algorithms.
- **Left out of the claims:** three `SignJWT` constructors (`auth-vercel-oidc.test.ts` 116-119, `vercel-marketplace-oidc.test.ts` 55-59, `world-id.test.ts` 51). They don't set an algorithm themselves.

**Plan (nothing changed yet)**
1. Decide the target for JWT signing. The ML-DSA JOSE algorithm names aren't final, and RSA-3072 is the allowed fallback.
2. Production verification can only move as far as the issuers allow. Vercel and World ID publish RS256 keys, so `algorithms: ["RS256"]` has to stay until they change. Track this as an external dependency. If an issuer offers RSA-3072 or better, set the verify allow-list to match.
3. For the tests, generate the keys with `modulusLength: 3072`, or switch to an allowed algorithm once the verifiers accept it. Keep a test that uses RS512 only if the verifier is meant to reject it.
4. Add a test that fails if a non-allowed algorithm gets into the verify allow-list.
5. Re-run the inventory after the changes.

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