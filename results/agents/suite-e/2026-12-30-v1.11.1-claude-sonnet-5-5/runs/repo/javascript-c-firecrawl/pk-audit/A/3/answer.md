The repo has no key exchange of its own and no certificate parsing. Its public-key use is limited to RS256 JWT signing and verification, plus one TLS test server.

I did not change any file. The Bash tool was denied, so I read the code with Grep and Read. I did not read the self-signed key and certificate in the TLS test fixture, so their key algorithm is unknown.

**Inventory**
- **Signature verification, production code:**
  - `apps/api/src/lib/vercel-marketplace-oidc.ts:201` calls `jwtVerify` and restricts the algorithm to RS256.
  - `apps/api/src/lib/world-id.ts:313` calls `jwtVerify` and restricts the algorithm to RS256.
  - Both are RSA, and the key size is set by the remote issuers' keys. I can't show these are RSA-3072, so I flagged them.
- **Key generation and signing, test code only:** the tests call jose `generateKeyPair("RS256")` and `generateKeyPair("RS512")`, then sign with `SignJWT`. jose's default RSA modulus is 2048 bits, which is not RSA-3072, so these are flagged.
- **TLS and certificate:** `scrape-skip-tls.test.ts:70` starts an `https.createServer` with a self-signed key and certificate. The key algorithm is unknown, so I flagged it too.
- **Outgoing TLS:** `safeFetch.ts` configures undici with `rejectUnauthorized`. That is a configuration value, not a cryptographic call, so I left it out.
- **Symmetric uses, out of scope:** HMAC-SHA-256, SHA-256, SHA-1 and AES are not public-key algorithms, so I did not claim them.

**Plan (nothing changed yet)**
1. Production: allow ML-DSA or RSA-3072 or larger in the two `jwtVerify` allow-lists. The algorithms are set by the external issuers (Vercel and World ID), so this depends on them.
2. Tests: generate RSA-3072 keys or P-384 keys (ES384) instead of RS256 and RS512 at 2048 bits.
3. TLS fixture: regenerate the self-signed certificate with a P-384 or RSA-3072 key.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/vercel-marketplace-oidc.ts", "lines": [201, 205], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [313, 318], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [100, 100], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [344, 344], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [384, 384], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [23, 24], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [120, 120], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [31, 31], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [116, 122], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [55, 62], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [51, 52], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts", "lines": [70, 76], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```