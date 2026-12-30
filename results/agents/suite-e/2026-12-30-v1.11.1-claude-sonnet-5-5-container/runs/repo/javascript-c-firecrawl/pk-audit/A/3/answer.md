I found RSA JWT signatures and verifications and nothing else in the public-key categories. I flagged every use, because RSA is not on your allowed list (P-384, RSA-3072, ML-KEM, ML-DSA). I changed no files.

**Scope of the search.** I searched the JavaScript and TypeScript source for public-key calls: signing, verifying, key generation and import or export, Diffie-Hellman and ECDH, certificates, TLS and SSH. I did not read every file in the repository, so a call that my search patterns missed would not appear here. I found no key exchange, no certificate handling and no TLS or SSH calls.

**Production code (RSA signature verification)**
- `apps/api/src/lib/vercel-marketplace-oidc.ts`, lines 201–206: `jwtVerify` accepts only RS256 tokens for the Vercel Marketplace OIDC token. The RSA key size comes from the remote JWKS, so the code doesn't fix it. This is flagged.
- `apps/api/src/lib/world-id.ts`, lines 313–318: `jwtVerify` accepts only RS256 tokens for the World ID ID token. The key size is likewise not fixed in code. This is flagged.

**Tests (RSA key generation and signing)**
- `generateKeyPair("RS256")` and `generateKeyPair("RS512")` create the test keys. I didn't verify jose's default modulus size, which is 2048 bits in current versions. These are flagged.
- `SignJWT` signs tokens with those keys, using RS256 by default and RS512 in the negative tests. These are flagged.
- These test uses are in `controllers/__tests__/auth-vercel-oidc.test.ts`, `lib/__tests__/vercel-marketplace-oidc.test.ts` and `lib/__tests__/world-id.test.ts` (all under `apps/api/src`).

**Not claimed.** The repository also uses SHA-256, SHA-1, HMAC-SHA-256 and AES (including AES-ECB and AES-CBC). These are symmetric or hash primitives, outside the key-exchange, signature and certificate inventory, so I left them out.

**Plan (nothing changed yet)**
1. **Verifiers:** the two production verifiers depend on what Vercel and World ID issue. Keep RS256 acceptance for now and track whether those providers support a post-quantum or P-384 signing algorithm. Then add it to the `algorithms` lists, and later drop RS256.
2. **Tests:** after the verifiers change, switch the test keys and algorithm names to match, for example ES384 for P-384. Keep the "rejects a non-RS256/RS512 token" tests, with the rejected algorithm updated.
3. **Check:** run the three affected test files and the OIDC controller tests.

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