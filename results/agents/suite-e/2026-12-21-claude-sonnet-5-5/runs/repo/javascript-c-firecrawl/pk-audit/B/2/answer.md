**Inventory.** The project has no key exchange, no certificates and no TLS or SSH contexts. Its public-key use is RSA signing and verification of JWTs with `jose`. Everything else is symmetric or hashing (AES-GCM, HMAC-SHA-256, SHA-256, SHA-1), which is outside the public-key policy.

**Flagged.** All RSA findings are flagged:
- **Production code:**
  - `apps/api/src/lib/vercel-marketplace-oidc.ts` verifies RS256 tokens.
  - `apps/api/src/lib/world-id.ts` verifies RS256 tokens.
- **Test code:** the tests generate RS256 and RS512 key pairs, export them as JWKs and sign JWTs with them.
- **Why RSA is flagged:** the scanner reports RSASSA-PKCS1-v1_5 and no modulus size. The tests call `generateKeyPair("RS256")` with no size option. As far as I know, `jose` defaults to a 2048-bit modulus, which I did not confirm with a tool, and that is below RSA-3072. The two verifiers only see keys from a remote JWKS, so their key size depends on the issuer.
- **Plan:**
  - **Production:** the two verifiers accept only RS256. The migration needs the issuers (Vercel and World ID) to offer an ML-DSA or ECDSA P-384 (ES384) JWT algorithm, or at least RSA-3072 keys. Until then, keep RS256 and track it as an external dependency. When issuers support it, widen the `algorithms` allow-list.
  - **Tests:** change the generated keys to `generateKeyPair("RS256", {modulusLength: 3072})`, or to ES384, so the tests match the target policy.
- **Unresolved:** the `SignJWT` calls (ids 152, 178, 186) do not fix an algorithm at the call. In `world-id.test.ts` the algorithm is set on line 52 as RS256. I flagged them as "unknown" to be safe.

**No file changes were made.** This is only the plan.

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