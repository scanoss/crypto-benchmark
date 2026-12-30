The repository is not ready for post-quantum cryptography. Every quantum-vulnerable use I found is RSA (RS256/RS512). All are JWT operations through the `jose` library.

**Production code (verification only, RS256):**
- `apps/api/src/lib/vercel-marketplace-oidc.ts:201-203` calls `jwtVerify` with `algorithms: ["RS256"]` on Vercel Marketplace OIDC tokens.
- `apps/api/src/lib/world-id.ts:313-316` calls `jwtVerify` with `algorithms: ["RS256"]` on World ID ID tokens.

**Test code (RSA key generation and signing):**
- `apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts`:
  - Lines 100 and 344 generate RS256 key pairs.
  - Line 384 generates an RS512 key pair.
  - Lines 116-130 sign an RS256 JWT.
- `apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts`:
  - Lines 23-24 generate RS256 key pairs.
  - Line 120 generates an RS512 key pair.
  - Lines 55-70 sign an RS256 JWT.
- `apps/api/src/lib/__tests__/world-id.test.ts`:
  - Line 31 generates an RS256 key pair.
  - Lines 51-58 sign an RS256 JWT.

I also saw `createRemoteJWKSet` at `world-id.ts:207`, which only fetches public keys, so I did not count it. The `exportJWK` calls only serialize public keys; I left them out because of the one-claim-per-use rule, not because they are safe. The only other cryptography I found is `crypto.subtle.digest` in `cache-service.ts:38`. I did not open that file, so I did not check which hash it uses. Hashes are not broken by quantum computers in the way RSA is, so I did not claim it.

I did not look at TLS, SSH or dependency code. My searches were pattern-based, so a use that none of my patterns matched would not appear here. Migrating means replacing RS256 verification with a post-quantum signature scheme once the token issuers (Vercel, World ID) support one. Until then, this code can't move on its own.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/vercel-marketplace-oidc.ts", "lines": [201, 203], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [313, 316], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [100, 100], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [344, 344], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [384, 384], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [116, 130], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [23, 23], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [24, 24], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [120, 120], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [55, 70], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [31, 31], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [51, 58], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"}
]}
```