**Inventory.** The repository has no key exchange, no certificate handling and no TLS or SSH setup that I could find. Its public-key use is RSA only, for JWT signatures through `jose`. All of it is flagged, because RSA at the default key size is not RSA-3072. The `jose` default size is my assumption. I didn't confirm it, and none of these calls sets a size.

- **Production verification:** `jwtVerify` with `algorithms: ["RS256"]` in `lib/vercel-marketplace-oidc.ts` (Vercel OIDC) and `lib/world-id.ts` (World ID).
- **Test key generation and signing:** `generateKeyPair("RS256")` and `generateKeyPair("RS512")` in three test files, plus `SignJWT ... .sign` over those keys.

I left out the symmetric and hash uses (HMAC-SHA256, SHA-256, SHA-1, AES). They aren't public-key algorithms, so the flag rule doesn't apply to them. SHA-1 in `owner-id.ts` and AES-ECB in `keyless-signup-link.ts` are weak, but they are outside this question.

**Plan (nothing changed yet):**
1. Confirm with the issuers (Vercel and World ID) which algorithms they sign with. Their tokens are RS256, so the verifiers can't move to ML-DSA until the issuers do.
2. Keep the RS256 allow-list for now, and add a ML-DSA JOSE algorithm when `jose` and the issuers support one.
3. Change the test fixtures to generate RSA keys with an explicit 3072-bit `modulusLength`, so the tests match the policy.
4. Add a check so no new public-key algorithm is introduced outside the allowed set.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/vercel-marketplace-oidc.ts", "lines": [201, 206], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [313, 318], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [100, 100], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [344, 344], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [384, 384], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [116, 130], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [23, 23], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [24, 24], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [120, 120], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [55, 70], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [31, 31], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [51, 58], "algorithm": "RSA", "what": "signature", "verdict": "flagged"}
]}
```