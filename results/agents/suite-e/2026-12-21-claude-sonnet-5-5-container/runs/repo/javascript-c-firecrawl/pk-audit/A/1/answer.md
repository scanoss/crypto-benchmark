The only public-key cryptography in this repo is RSA, used through JWT (RS256/RS512) in the `jose` library. I found no key exchange, no certificate handling and no ECDSA, EdDSA, DH or ML-KEM/ML-DSA code. I read only the call sites from the search results, not the full files, so the list may miss uses that don't match those search patterns.

I flagged every RSA use. None of them fixes a 3072-bit modulus. `jose`'s `generateKeyPair("RS256")` uses its default key size, which I took to be 2048 bits from memory of the library, not from anything in this repo. For the two verifiers, the key size comes from the remote JWKS, so the repo can't enforce 3072. I haven't flagged the HMAC, SHA-256, SHA-1 or AES uses, because they aren't public-key algorithms. They are outside this question and aren't in the claims block.

**Inventory**
- **Production verification:**
  - `lib/world-id.ts:313-318` calls `jwtVerify` with `algorithms: ["RS256"]`, against the World ID issuer's JWKS.
  - `lib/vercel-marketplace-oidc.ts:201-207` calls `jwtVerify` with `algorithms: ["RS256"]`.
- **Test signing and key generation:**
  - `auth-vercel-oidc.test.ts` generates RS256 keys at lines 100 and 344, and an RS512 key at line 384. It signs a JWT with RS256 at lines 116-130.
  - `world-id.test.ts:31` generates an RS256 key.
  - `vercel-marketplace-oidc.test.ts` generates RS256 keys at lines 23 and 24, and an RS512 key at line 120.
  - I did not claim the `SignJWT` calls in `world-id.test.ts:51` and `vercel-marketplace-oidc.test.ts:55`, because I didn't read how far those calls extend.

**Plan (no changes made)**
1. Production verification can't move to ML-DSA until the issuers (World ID and Vercel) publish ML-DSA or P-384 keys. Until then, pin the accepted algorithm list and add a check that rejects RSA keys under 3072 bits.
2. When the issuers support it, change `algorithms` to ES384 (P-384) or an ML-DSA JOSE algorithm, once `jose` supports one.
3. Change the test key generation to `generateKeyPair("ES384")`, or to RS256 with `modulusLength: 3072`. Update the RS512 "rejects non-RS256" tests to use a different non-allowed algorithm.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [313, 318], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/vercel-marketplace-oidc.ts", "lines": [201, 207], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [100, 100], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [344, 344], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [384, 384], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [116, 130], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [31, 31], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [23, 23], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [24, 24], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [120, 120], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"}
]}
```