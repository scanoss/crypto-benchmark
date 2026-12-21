**No, this repository is not ready for post-quantum cryptography.** The scanner found 20 uses of RSA signatures (RS256 and RS512) through the `jose` library. Shor's algorithm on a quantum computer breaks all of them. It found no key-exchange or public-key-encryption uses.

I relied on the scanner's inventory and did not open the source files myself.

**Production code (2 uses, both JWT signature verification):**
- `apps/api/src/lib/vercel-marketplace-oidc.ts:201-206` verifies Vercel OIDC tokens with RS256.
- `apps/api/src/lib/world-id.ts:313-318` verifies World ID ID tokens with RS256.

**Test code (13 uses):** these generate RSA key pairs, export public keys as JWKs and sign tokens.
- `apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts`: lines 100, 101, 344, 345-349, 384 and 386.
- `apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts`: lines 23, 24, 25-29, 30, 120 and 126.
- `apps/api/src/lib/__tests__/world-id.test.ts`: lines 31, 33 and 52.

**Left out of the list:**
- `SignJWT` calls at `auth-vercel-oidc.test.ts:116-119`, `vercel-marketplace-oidc.test.ts:55-59` and `world-id.test.ts:51`. At those lines the algorithm isn't fixed, so I didn't list them as RSA.
- The other findings, which are not public-key cryptography: SHA-256, HMAC-SHA-256, AES and random-number generation. I did not review these. The scanner marks them as not applicable or not assessed for post-quantum risk.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[101,101],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[345,349],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[386,386],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[25,29],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[30,30],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[126,126],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[33,33],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[52,52],"algorithm":"RSA","what":"signature","verdict":""}
]}
```