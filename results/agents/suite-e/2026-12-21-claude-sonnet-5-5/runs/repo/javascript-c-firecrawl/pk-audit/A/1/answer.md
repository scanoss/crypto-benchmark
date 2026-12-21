**Inventory.** The project has no key exchange, no certificates and no TLS or SSH contexts. Its only public-key use is RSA JWT signing and verification (RS256 and RS512). That covers the Vercel Marketplace OIDC and World ID code and their tests.

- **Production code:** two RS256 verifications with `jwtVerify`. They are in `apps/api/src/lib/vercel-marketplace-oidc.ts` (lines 201–206) and `apps/api/src/lib/world-id.ts` (lines 313–318). The remote JWKS fetch (`createRemoteJWKSet`) is a key-source lookup, so I did not count it as a use.
- **Tests:** RSA key generation and JWT signing with `jose`. The tests use `generateKeyPair("RS256")` and `generateKeyPair("RS512")`, then sign with `SignJWT`.
- **Not public-key:** HMAC-SHA-256, SHA-256 and `randomUUID` calls also appear in the code. Your question covers only public-key algorithms, so I left them out of the claims.

**Flagging.** The allowed set is P-384, RSA-3072, ML-KEM and ML-DSA. The RSA key size isn't visible in any of these calls. `jose` `generateKeyPair` defaults to a 2048-bit modulus, and the verification calls don't fix a size at all. I flagged every RSA use, because I can't confirm 3072 bits for any of them.

**Plan (nothing changed yet).**
1. Confirm which key sizes Vercel and World ID actually publish in their JWKS. This is the only way to settle whether the two verifications meet RSA-3072. We don't control those keys, so a fix may depend on the providers.
2. In the tests, pass `modulusLength: 3072` to `generateKeyPair`, or switch to ES384 (P-384), so the fixtures match the allowed set.
3. In the two verifiers, widen `algorithms` to include `ES384` (and ML-DSA when `jose` supports it). Keep RS256 only while the providers require it.
4. Re-run the OIDC and World ID tests.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[116,130],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[55,70],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[51,58],"algorithm":"RSA","what":"signature","verdict":"flagged"}
]}
```