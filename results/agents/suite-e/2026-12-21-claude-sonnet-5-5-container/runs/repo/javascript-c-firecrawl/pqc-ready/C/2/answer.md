No, the repository is not ready for post-quantum cryptography. Every quantum-vulnerable use the inventory found is RSA, used in JSON Web Token (JWT) signing and verification through the `jose` library. I found no ECDSA, ECDH, DH or other public-key uses. I took these from the scanner's inventory and did not open the source files myself.

**Production code (2 uses, both RSA RS256 signature verification):**
- `apps/api/src/lib/vercel-marketplace-oidc.ts:201-206` verifies Vercel OIDC tokens with `jwtVerify`.
- `apps/api/src/lib/world-id.ts:313-318` verifies World ID ID tokens with `jwtVerify`.

**Test code (RSA key generation and JWK export, with RS256 or RS512):**
- `auth-vercel-oidc.test.ts`: lines 100, 101, 344, 345-349, 384 and 386.
- `vercel-marketplace-oidc.test.ts`: lines 23, 24, 25-29, 30, 120 and 126.
- `world-id.test.ts`: lines 31, 33 and 52.

Two things the claims below leave out:
- The scanner also lists `new SignJWT(...)` calls (`auth-vercel-oidc.test.ts:116-119`, `vercel-marketplace-oidc.test.ts:55-59`, `world-id.test.ts:51`). They do not fix an algorithm, so I left them out as separate uses. Where the algorithm is set, it is already covered by the lines above.
- The scanner reported no other findings as vulnerable.

The production code only verifies tokens signed by external issuers (Vercel and World ID). Moving off RSA therefore depends on those issuers changing the algorithm they sign with, and the verify allow-lists (`algorithms: ["RS256"]`) would then need updating.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[101,101],"algorithm":"RSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[345,349],"algorithm":"RSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[386,386],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[25,29],"algorithm":"RSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[30,30],"algorithm":"RSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[126,126],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[33,33],"algorithm":"RSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[52,52],"algorithm":"RSA","what":"signature","verdict":"vulnerable"}
]}
```