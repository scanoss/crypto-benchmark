**No, this repository is not ready for post-quantum cryptography.** The only quantum-vulnerable public-key use I found is RSA signatures (RS256 and RS512) through the `jose` library. I found no key exchange, public-key encryption, ECDSA, Ed25519 or DH.

I used the scanner inventory only and did not open the source files. The scanner flagged 22 findings as vulnerable, and all 22 are RSA in the project's own code. Two of them are in production code and the rest are in tests.

**Production code:**
- `apps/api/src/lib/vercel-marketplace-oidc.ts`, lines 201–206: verifies Vercel OIDC tokens with `jwtVerify`, restricted to RS256.
- `apps/api/src/lib/world-id.ts`, lines 313–318: verifies World ID ID tokens with `jwtVerify`, restricted to RS256.

**Test code** (generating RS256/RS512 keys, exporting public keys as JWK, and signing JWTs):
- `apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts`
- `apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts`
- `apps/api/src/lib/__tests__/world-id.test.ts`

**Not counted as vulnerable:**
- AES-256-GCM, AES-128, SHA-256 and HMAC-SHA-256 are symmetric or hash primitives. I treated them as not broken by a quantum computer.
- I left out three `SignJWT` constructor calls because the call itself doesn't fix an algorithm. They are `auth-vercel-oidc.test.ts` lines 116–119, `vercel-marketplace-oidc.test.ts` lines 55–59 and `world-id.test.ts` line 51.
- The scanner also lists each generated private key as separate key material. I merged those into the `generateKeyPair` claims, since each is the same call.

**Migration:** the signature verification in the two production files is the real migration item, because those tokens come from external issuers (Vercel and World ID). The project can't switch algorithms until those issuers do. The tests will need updating at the same time.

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
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[51,52],"algorithm":"RSA","what":"signature","verdict":""}
]}
```