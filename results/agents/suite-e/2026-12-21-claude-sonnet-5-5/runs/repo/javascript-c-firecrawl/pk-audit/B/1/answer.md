**Findings.** The project uses no key exchange and no certificates. Its only public-key cryptography is RSA, in JWT signing and verification through `jose`, and every RSA use is flagged. The scanner doesn't report a key size, and `jose`'s `generateKeyPair` defaults to 2048 bits, which I'm assuming here. RS256 and RS512 are not P-384, RSA-3072, ML-KEM or ML-DSA, so I flag them all.

- **Production code:** two verification calls, both pinned to RS256. They are `jwtVerify` for Vercel marketplace OIDC tokens (`apps/api/src/lib/vercel-marketplace-oidc.ts`, lines 201-206) and for the World ID ID token (`apps/api/src/lib/world-id.ts`, lines 313-318).
- **Test code:** RS256 and RS512 key generation, JWK export and JWT signing in three test files. These mirror the production algorithm, so changing production will break them.
- **Not public-key:** the AES-256-GCM, HMAC-SHA-256, SHA-256 and random-number uses are symmetric or hash primitives, so I did not claim them.
- **Public-key material I didn't claim:** `createLocalJWKSet` and `createRemoteJWKSet` (`vercel-marketplace-oidc.ts` line 114, `world-id.ts` line 207) only load public keys, so I left them out.
- **Unfixed algorithm:** the bare `new SignJWT(...)` calls don't set an algorithm in the call itself, so I report them as "unknown". I flagged them because they can't be shown to be allowed.

**Plan (nothing changed yet):**
1. **Verifiers:** the two verifiers accept only RS256 because the issuers (Vercel and World ID) sign with RSA. We can't move these to ML-DSA unilaterally. First check whether the issuers publish JWKS with other algorithms. Until then, keep RS256, require RSA keys of at least 3072 bits, and record an exception.
2. **Algorithm configuration:** move the algorithm lists into one configuration point so a PQ or hybrid algorithm can be added without code changes.
3. **Tests:** parameterise the test key generation, using RSA with `modulusLength: 3072` or a P-384 algorithm (ES384). Keep RS512 only where a test checks that it is rejected.
4. **Verification:** re-run the inventory afterwards and confirm that no flagged use remains except the documented exceptions.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"flagged"},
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