I audited the repository and found no post-quantum or P-384 use. Every public-key use is RSA with RS256 or RS512, through the `jose` library. I didn't change any file. I couldn't run Bash, so I took line numbers from search results and didn't read the surrounding code.

**Inventory**

- **JWT verification (source, 2 uses):** RS256 signatures are verified in `vercel-marketplace-oidc.ts:201` and `world-id.ts:313`. Both call `jwtVerify` with `algorithms: ["RS256"]`, against keys fetched from a remote JWKS. Both are flagged, because the RSA key size isn't visible in the code and RS256 is RSA with SHA-256. The size is set by the issuer's JWKS. I only know it isn't fixed to 3072 here.
- **Test key generation and signing:** the tests call `generateKeyPair("RS256")` or `generateKeyPair("RS512")`. They also sign JWTs with `SignJWT`.
  - `auth-vercel-oidc.test.ts`: key generation at lines 100, 344 and 384, and signing at 116.
  - `vercel-marketplace-oidc.test.ts`: key generation at lines 23, 24 and 120, and signing at 55.
  - `world-id.test.ts`: key generation at line 31 and signing at 51.
  - All of these are flagged.
- **Not public-key, so not claimed:**
  - HMAC-SHA256 and SHA-256/SHA-1 hashing.
  - AES-GCM, AES-CBC and AES-ECB.
  - `randomBytes`.
  - I found no key exchange, certificate handling, or TLS/SSH context setup in the project's own code.

**Plan (nothing changed yet)**

1. Confirm the JWKS key sizes of the Vercel and World ID issuers. Those issuers pick the algorithm, so the verifiers can't move off RS256 alone.
2. Add a configurable algorithm allow-list in both verifiers. It would start with RS256 plus a PQ-ready slot, and a hybrid or ML-DSA option once `jose` and the issuers support it.
3. Switch the test fixtures to a shared helper. It would generate RSA-3072 keys, or ML-DSA when it's available, so the tests stop encoding RS256 and RS512.
4. Keep the symmetric and hash uses as they are. AES-128-ECB in `keyless-signup-link.ts` is a separate weakness, but it isn't public-key.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/vercel-marketplace-oidc.ts", "lines": [201, 204], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [313, 317], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [100, 100], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [344, 344], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [384, 384], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [116, 116], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [23, 23], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [24, 24], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [120, 120], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [55, 55], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [31, 31], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [51, 52], "algorithm": "RSA", "what": "signature", "verdict": "flagged"}
]}
```