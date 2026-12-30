RSA with RS256 is the only public-key cryptography I found in the project's JS/TS. I found no key exchange (ECDH or DH) and no certificate handling (X.509). All of the RSA uses are flagged. Nothing is P-384, RSA-3072, ML-KEM or ML-DSA, so none is allowed.

**Flagged**
- `apps/api/src/lib/vercel-marketplace-oidc.ts:201-206`: `jwtVerify` with `algorithms: ["RS256"]` verifies RSA signatures on Vercel OIDC tokens.
- `apps/api/src/lib/world-id.ts:313-318`: `jwtVerify` with `algorithms: ["RS256"]` verifies RSA signatures on World ID id-tokens.
- Test files: `generateKeyPair("RS256")` and `generateKeyPair("RS512")` create RSA keys. These are in `auth-vercel-oidc.test.ts` (lines 100, 344, 384), `vercel-marketplace-oidc.test.ts` (lines 23, 24, 120) and `world-id.test.ts` (line 31).
- The tests also sign tokens with `SignJWT` using RS256, which I did not list as claims. The call spans lines I did not read in full. I only saw these start lines: `auth-vercel-oidc.test.ts:116`, `vercel-marketplace-oidc.test.ts:55` and `world-id.test.ts:51`.

**Symmetric and hash uses I did not claim**
These are not public-key algorithms, so I left them out of the claims. The HMAC-SHA-256 and SHA-256 uses are widespread. AES-GCM, AES-CBC and AES-ECB appear in `keyless-signup-link.ts`, `org-secret-crypto.ts`, `world-id.ts` and `slack/crypto.ts`. SHA-1 is in `owner-id.ts:10`.

**Plan (nothing changed yet)**
1. Production verifiers: the Vercel and World ID issuers choose the token algorithm, not this project. Check which algorithms those issuers can offer. Keep RS256 only for interoperability, and add an ML-DSA or P-384 (ES384) option once the issuers support it.
2. Tests: change the keys the tests generate to ES384 or RSA-3072 (RS384) so they match whatever the verifiers accept.
3. Re-run the OIDC and World ID test suites after each change.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/vercel-marketplace-oidc.ts", "lines": [201, 206], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [313, 318], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [100, 100], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [344, 344], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [384, 384], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [23, 23], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [24, 24], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [120, 120], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [31, 31], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"}
]}
```