I found no key exchange and no certificates. The only public-key use is RSA through `jose`, and all of it is flagged. The inventory is the only thing I checked. I did not open any source files, so the key sizes and the `SignJWT` algorithm choices are unverified.

**Inventory**
- **Signatures:** RS256 and RS512 (RSASSA-PKCS1-v1_5) appear in two places:
  - **Production verification:** `jwtVerify` with `algorithms: ["RS256"]` in `apps/api/src/lib/vercel-marketplace-oidc.ts` and `apps/api/src/lib/world-id.ts`.
  - **Test code:** RSA key generation, JWK export and signing in three test files.
- **Key exchange:** none found.
- **Certificates:** none found.
- **Other crypto, not public-key:**
  - AES-256-GCM, SHA-256 and HMAC-SHA-256 appear elsewhere in the inventory. Examples are `org-secret-crypto.ts`, `world-id.ts` and the Slack `crypto.ts`.
  - The inventory also lists AES-128-CBC, AES-128-ECB and one SHA-1 use.
  - These are outside the public-key rule, so I left them out of the claims.

**Flagging**
- RSA is flagged everywhere. The allowed set is P-384, RSA-3072, ML-KEM and ML-DSA. Nothing in the inventory shows an RSA key size, and `jose` `generateKeyPair("RS256")` defaults to 2048 bits unless a size is passed. I therefore treated none of these RSA uses as RSA-3072.
- I left out `SignJWT` calls that fix no algorithm: `auth-vercel-oidc.test.ts:116-119`, `vercel-marketplace-oidc.test.ts:55-59` and `world-id.test.ts:51`. The RS256 header on the line after `world-id.test.ts:51` is claimed instead.

**Plan** (nothing changed yet)
1. **Production verifiers.** The two `jwtVerify` calls check tokens from external issuers (Vercel and World ID). Their algorithm is set by the issuer, so we cannot change it ourselves. Keep RS256 only if the issuer's JWKS RSA keys are at least 3072 bits. Otherwise ask the issuer to move or accept the risk, and record that decision. ML-DSA JWT algorithms are not yet standard in `jose`, so this is a tracked item rather than a code change.
2. **Tests.** Switch the generated test keys to RS256 with `modulusLength: 3072`, or to ES384 (P-384) if the verifiers allow it. The verifiers' `algorithms` lists would need updating to match.
3. **Re-scan.** Run the inventory again afterwards and confirm no flagged uses remain beyond the externally controlled verifiers.

```json
{"claims": [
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
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[52,52],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"flagged"}
]}
```