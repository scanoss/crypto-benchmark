The repository is not post-quantum ready. Everything I found that a quantum computer breaks is RSA (RS256/RS512) used through the `jose` library for JWT signatures. I found no key exchange, public-key encryption, TLS/SSH setup or other asymmetric calls, though my searches were pattern-based and not exhaustive. The other crypto I saw is symmetric or hash-based, which is outside this question. That is the `crypto.subtle.digest` call in `fire-pdf/cache-service.ts` and an HMAC-style `sign()` helper in `alexandria-feedback-token.ts`. I did not open either file, so I did not list them.

**Production code (RSA signature verification, RS256 only)**
- `apps/api/src/lib/vercel-marketplace-oidc.ts:201-206`: `jwtVerify` checks Vercel Marketplace OIDC tokens, with `algorithms: ["RS256"]`.
- `apps/api/src/lib/world-id.ts:313-318`: `jwtVerify` checks World ID ID tokens against a remote JWKS, with `algorithms: ["RS256"]`.

**Test code (RSA key generation and signing)**
- `apps/api/src/lib/__tests__/world-id.test.ts`:
  - 31: `generateKeyPair("RS256")`.
  - 51-58: `SignJWT … .sign()`.
- `apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts`:
  - 23, 24: `generateKeyPair("RS256")`.
  - 120: `generateKeyPair("RS512")`.
  - 59-70: `SignJWT … .sign()`.
- `apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts`:
  - 100, 344: `generateKeyPair("RS256")`.
  - 384: `generateKeyPair("RS512")`.
  - 120-130: `SignJWT … .sign()`.

To migrate, the two verifiers would need a post-quantum signature scheme. That also depends on what Vercel and World ID issue, since they control the signing side. The tests would then need to follow.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/vercel-marketplace-oidc.ts", "lines": [201, 206], "algorithm": "RSA", "what": "signature", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [313, 318], "algorithm": "RSA", "what": "signature", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [31, 31], "algorithm": "RSA", "what": "key-generation", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [51, 58], "algorithm": "RSA", "what": "signature", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [23, 23], "algorithm": "RSA", "what": "key-generation", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [24, 24], "algorithm": "RSA", "what": "key-generation", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [120, 120], "algorithm": "RSA", "what": "key-generation", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [59, 70], "algorithm": "RSA", "what": "signature", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [100, 100], "algorithm": "RSA", "what": "key-generation", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [344, 344], "algorithm": "RSA", "what": "key-generation", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [384, 384], "algorithm": "RSA", "what": "key-generation", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [120, 130], "algorithm": "RSA", "what": "signature", "verdict": "quantum-vulnerable"}
]}
```