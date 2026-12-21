No, this repository is not ready for post-quantum cryptography. Every quantum-vulnerable use I found is RSA (RS256 or RS512) through the `jose` library. I found no ECDSA, ECDH, DH or X25519, and no post-quantum algorithms. I relied on the scanner inventory and did not open the source files.

**Production code (2 uses):**
- `apps/api/src/lib/vercel-marketplace-oidc.ts:201-206` verifies Vercel OIDC tokens with `jwtVerify`, restricted to RS256.
- `apps/api/src/lib/world-id.ts:313-318` verifies World ID tokens with `jwtVerify`, restricted to RS256.

The two JWKS loaders at `vercel-marketplace-oidc.ts:114` and `world-id.ts:207` load RSA public keys for those checks. I have not listed them as separate uses.

**Test code (RSA key generation, JWK export and JWT signing):**
- `apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts`: lines 100, 101, 344, 345-349, 384 and 386.
- `apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts:116-119` builds a JWT with `SignJWT`, but the scanner did not label an algorithm for it.
- `apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts`: lines 23, 24, 25-29, 30, 120 and 126.
- `apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts:55-59` builds a JWT with `SignJWT`, and again no algorithm was labelled.
- `apps/api/src/lib/__tests__/world-id.test.ts`: lines 31, 33 and 52.
- `apps/api/src/lib/__tests__/world-id.test.ts:51` builds a JWT with `SignJWT`, and again no algorithm was labelled.

Three claims below are RS256, RS512 and RS256 verify tokens or keys that the scanner marked vulnerable. I did not check the source to confirm that line 101, line 121 and line 126 in the respective files are signing or key-export calls, so treat those entries as scanner-reported.

The other cryptography is quantum-safe at the sizes used: AES-256-GCM, SHA-256 and HMAC-SHA-256. AES-128-CBC and AES-128-ECB are also in the inventory. They are not public-key uses, so I left them out. The practical migration work is the two RS256 verifiers, which depend on the issuers (Vercel and World ID) moving to post-quantum signatures. The test code would need the same change.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[101,101],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[116,119],"algorithm":"unknown","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[345,349],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[386,386],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[25,29],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[30,30],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[55,59],"algorithm":"unknown","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[121,121],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[126,126],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[33,33],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[51,52],"algorithm":"RSA","what":"signature","verdict":""}
]}
```