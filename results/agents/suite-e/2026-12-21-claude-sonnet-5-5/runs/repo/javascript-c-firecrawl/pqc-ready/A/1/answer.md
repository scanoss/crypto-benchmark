The repository is not ready for post-quantum cryptography. Every quantum-vulnerable use I found is RSA, used for JWT signatures (RS256 and RS512). I found no post-quantum algorithms.

**Production code (RSA signature verification)**
- `apps/api/src/lib/vercel-marketplace-oidc.ts` lines 201–206: `jwtVerify` with `algorithms: ["RS256"]` checks Vercel Marketplace OIDC tokens.
- `apps/api/src/lib/world-id.ts` lines 313–318: `jwtVerify` with `algorithms: ["RS256"]` checks World ID ID tokens.

**Tests (RSA key generation)**
- `auth-vercel-oidc.test.ts`: `generateKeyPair` at lines 100, 344 (RS256) and 384 (RS512).
- `vercel-marketplace-oidc.test.ts`: `generateKeyPair` at lines 23, 24 (RS256) and 120 (RS512).
- `world-id.test.ts`: `generateKeyPair` at line 31 (RS256).

These test files also build tokens with `SignJWT`, but I did not list those calls as claims. I only searched for matching call names and did not read each call's full line range, so the claim list may be incomplete.

**Not affected**
- `cache-service.ts` line 38 uses `crypto.subtle.digest`, which is a hash, so I did not report it.
- `safeFetch.ts` only sets the `rejectUnauthorized` option for HTTPS fetches, so I did not report it either.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":""}
]}
```