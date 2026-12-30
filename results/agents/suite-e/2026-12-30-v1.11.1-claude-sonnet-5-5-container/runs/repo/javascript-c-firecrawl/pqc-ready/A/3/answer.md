**The repository is not ready for post-quantum cryptography.** Every quantum-vulnerable use I found is RSA (RS256), used for JWT signatures. I found no key exchange, public-key encryption, TLS, SSH or certificate calls. The other crypto calls are HMAC-SHA-256 and a SHA digest, which a quantum computer doesn't break. I did not list those.

**Production code**
- `apps/api/src/lib/vercel-marketplace-oidc.ts:201-206` verifies Vercel Marketplace OIDC tokens with `jwtVerify`, accepting RS256 only.
- `apps/api/src/lib/world-id.ts:313-318` verifies the World ID id_token with `jwtVerify`, accepting RS256 only. The keys come from a remote JWKS.

Both verify tokens signed by external issuers, so migrating them depends on those issuers moving to a post-quantum algorithm.

**Test code**
- `apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts`: `generateKeyPair` with RS256 at line 100, RS256 again at line 344, and RS512 at line 384. `SignJWT` signing at lines 116-130.
- `apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts`: `generateKeyPair` with RS256 at lines 23 and 24, and RS512 at line 120. `SignJWT` signing at lines 56-70.
- `apps/api/src/lib/__tests__/world-id.test.ts`: `generateKeyPair` with RS256 at line 31. `SignJWT` signing at lines 50-58.

I did not open the `SignJWT` call sites in the test files, so the start lines for those signing claims (116, 56 and 50) are estimates. The end lines are exact.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/vercel-marketplace-oidc.ts", "lines": [201, 206], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [313, 318], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [100, 100], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [116, 130], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [344, 344], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [384, 384], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [23, 23], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [24, 24], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [56, 70], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [120, 120], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [31, 31], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [50, 58], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"}
]}
```