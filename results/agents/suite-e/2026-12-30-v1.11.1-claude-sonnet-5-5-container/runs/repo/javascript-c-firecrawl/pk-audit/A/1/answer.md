The project has no key exchange, no certificate handling and no ML-KEM or ML-DSA. Its only public-key use is RSA (RS256/RS512) JWT signing and verification through `jose`. I flag all of it, because RSA is not on your allowed list and no code sets a key size. `jose` generates 2048-bit RSA keys by default, which is below RSA-3072. I did not check which key sizes the external issuers' JWKS endpoints use.

**Inventory**
- **Production verification, flagged:**
  - `lib/vercel-marketplace-oidc.ts:201` verifies Vercel Marketplace OIDC tokens with `jwtVerify`, restricted to RS256.
  - `lib/world-id.ts:313` verifies World ID ID tokens with `jwtVerify`, restricted to RS256.
  - `lib/world-id.ts:207` builds a remote JWKS key set with `createRemoteJWKSet`, which fetches the issuer's RSA public keys.
- **Test code, flagged:** the three test files below call `generateKeyPair("RS256")` or `generateKeyPair("RS512")`, sign tokens with `SignJWT`, and export public keys with `exportJWK`.
  - `controllers/__tests__/auth-vercel-oidc.test.ts`
  - `lib/__tests__/vercel-marketplace-oidc.test.ts`
  - `lib/__tests__/world-id.test.ts`
- **Not flagged:** SHA-256, SHA-1 and HMAC-SHA-256 calls (`createHash`, `createHmac`, `subtle.digest`) are symmetric or hash uses, not public-key algorithms. I left them out of the claims, because you asked about key exchange, signatures and certificates. `owner-id.ts` uses SHA-1 for hashing, which you may still want to review.
- **Not covered:** my last search was limited to RSA, JWT and certificate patterns, so I did not re-inventory hash uses beyond the first scan.

**Plan (no files changed)**
1. Ask the Vercel and World ID issuers to move their JWKS to a PQ-safe or allowed algorithm. Today they dictate RS256, so this depends on them.
2. Make the `algorithms` allow-lists in `jwtVerify` configurable, so ML-DSA or ES384 (P-384) can be added once `jose` supports them.
3. Update the tests to generate keys for the new algorithm, and keep the RS512 "reject" tests as negative cases.
4. Review SHA-1 in `owner-id.ts`.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/vercel-marketplace-oidc.ts", "lines": [201, 206], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [313, 318], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [207, 207], "algorithm": "RSA", "what": "key", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [100, 100], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [344, 344], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [384, 384], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [116, 126], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [23, 23], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [24, 24], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [120, 120], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [55, 66], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [31, 31], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [51, 57], "algorithm": "RSA", "what": "signature", "verdict": "flagged"}
]}
```