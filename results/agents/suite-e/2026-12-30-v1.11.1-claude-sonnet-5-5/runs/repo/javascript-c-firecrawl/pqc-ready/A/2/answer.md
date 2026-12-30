**The repository is not ready for post-quantum cryptography.** Every public-key use I found is RSA (RS256/RS512 JWT signatures), and a quantum computer breaks RSA. The one TLS server is a test fixture, and its key type is unknown to me (see below). I found no post-quantum algorithms. I searched the JS/TS source with grep and read the call sites. I did not run any code.

**Production code**
- `apps/api/src/lib/vercel-marketplace-oidc.ts:201-206` verifies Vercel OIDC JWTs with `jwtVerify`, restricted to RS256 (RSA).
- `apps/api/src/lib/world-id.ts:313-318` verifies World ID id-tokens with `jwtVerify`, restricted to RS256 (RSA).

**Test code (RSA)**
- `apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts`:
  - Lines 100, 344 and 384 generate RSA key pairs (RS256, RS256 and RS512).
  - Lines 116-130 sign a JWT with `SignJWT`, RS256 by default.
- `apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts`:
  - Lines 23, 24 and 120 generate RSA key pairs (RS256, RS256 and RS512).
  - Lines 55-70 sign a JWT with `SignJWT`, RS256 by default.
- `apps/api/src/lib/__tests__/world-id.test.ts`:
  - Line 31 generates an RSA key pair (RS256).
  - Lines 51-58 sign a JWT with `SignJWT` using RS256.

**TLS test fixture**
- `apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts:70-76` starts an HTTPS server with a hard-coded self-signed key and certificate. The key type is not visible at the call, so I list the algorithm as "unknown". It is probably RSA or ECDSA, and either one is quantum-vulnerable.

**Not counted**
- `apps/api/src/scraper/scrapeURL/engines/pdf/fire-pdf/cache-service.ts:38` is a SHA digest. Hashing is not public-key cryptography.
- `apps/api/src/lib/alexandria-feedback-token.ts` calls a `sign` function. I didn't read it, so I can't say what it does. A symmetric MAC would not be affected.

To migrate, the two production verifiers need to accept a post-quantum or hybrid JWT signature scheme once the issuers (Vercel and World ID) support one. The tests would change with them.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/vercel-marketplace-oidc.ts", "lines": [201, 206], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [313, 318], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [100, 100], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [344, 344], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [384, 384], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [116, 130], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [23, 23], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [24, 24], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [120, 120], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [55, 70], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [31, 31], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [51, 58], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts", "lines": [70, 76], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```