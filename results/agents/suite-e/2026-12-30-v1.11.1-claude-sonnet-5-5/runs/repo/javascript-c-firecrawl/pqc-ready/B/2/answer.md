**The repository is not ready for post-quantum cryptography.** All the quantum-vulnerable public-key use I found is RSA, used for JWT (RS256 and RS512) signing and verification. I found no key exchange and no public-key encryption.

I searched the whole inventory, which has 303 findings. I read every finding flagged vulnerable (17) and every signature finding (15). I also read the one TLS finding.

**Production code: two RS256 verifications**
- `apps/api/src/lib/vercel-marketplace-oidc.ts:201-206` verifies Vercel OIDC tokens with `jwtVerify`, restricted to RS256.
- `apps/api/src/lib/world-id.ts:313-318` verifies World ID id-tokens with `jwtVerify`, restricted to RS256.

Both use RSA only to check tokens that someone else signed. Moving off RSA therefore depends on what those issuers support, not just on this repository.

**Test code: RSA key generation and signing**
These are all in test files. They create throwaway RSA keys and sign test JWTs.
- `apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts`
  - Line 100: RS256 key generation.
  - Line 344: RS256 key generation.
  - Line 384: RS512 key generation.
  - Line 386: RS512 signing.
- `apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts`
  - Line 23: RS256 key generation.
  - Line 24: RS256 key generation.
  - Line 120: RS512 key generation.
  - Line 126: RS512 signing.
- `apps/api/src/lib/__tests__/world-id.test.ts`
  - Line 31: RS256 key generation.
  - Line 52: RS256 signing.

I left out the generic `SignJWT` calls (in `auth-vercel-oidc.test.ts`, `vercel-marketplace-oidc.test.ts` and `world-id.test.ts`). The scanner doesn't fix an algorithm for them. They duplicate the RS256 and RS512 signing lines above.

**Other findings**
- `apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts:70-76` opens a TLS server with a self-signed key and certificate (`https.createServer`). The scanner doesn't say which key type the certificate uses, and I didn't open the file. I'm listing it as unknown, and it needs a manual check.
- The rest of the inventory isn't broken by a quantum computer: SHA-256, HMAC-SHA-256, AES-256-GCM, and random number generation. The scanner also lists one SHA-1 use, one AES-128-CBC use and one AES-128-ECB use. I didn't assess those.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/vercel-marketplace-oidc.ts", "lines": [201, 206], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [313, 318], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [100, 100], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [344, 344], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [384, 384], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [386, 386], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [23, 23], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [24, 24], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [120, 120], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [126, 126], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [31, 31], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [52, 52], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts", "lines": [70, 76], "algorithm": "unknown", "what": "certificate", "verdict": "unknown"}
]}
```