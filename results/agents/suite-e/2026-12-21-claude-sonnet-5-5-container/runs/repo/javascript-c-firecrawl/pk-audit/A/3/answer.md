**Inventory.** Every public-key use is RSA through `jose` (RS256 or RS512), plus one TLS server in a test. None of it is P-384, RSA-3072, ML-KEM or ML-DSA, so I flagged all of it. I could not confirm the key size of any RSA key.

- **JWT verification (production code).** `vercel-marketplace-oidc.ts:201` and `world-id.ts:313` call `jwtVerify` restricted to RS256. The verifying key comes from a remote JWKS, so its size is not visible in the repo.
- **JWT signing and key generation (tests only).** The tests build RS256 keys with `generateKeyPair`, sign tokens with `SignJWT`, and use RS512 in a few negative tests. `jose` generates 2048-bit RSA keys by default, which is below 3072.
- **TLS and certificate (test only).** `scrape-skip-tls.test.ts:70-77` starts an `https.createServer` with an embedded self-signed key and certificate. I did not decode the PEM, so the key algorithm is unknown. I flagged it because it cannot be shown to be allowed.
- **SHA-256.** `crypto.subtle.digest` in `cache-service.ts:38` is a hash, not a public-key use. It is allowed.
- **Not reported.** The `createHmac` call in `parse.test.ts` and the `randomUUID` calls are symmetric or non-cryptographic, so they are outside the key-exchange, signature and certificate inventory. There is no key exchange anywhere in the repo.

**Plan (nothing changed yet).**
1. Production verifiers: RS256 is the only algorithm they accept, and the issuers (Vercel, World ID) control what they sign with. The code can only move once those issuers publish a different algorithm, such as ML-DSA or ECDSA P-384 (ES384). Make the `algorithms` allow-list configurable so it can accept both during a transition.
2. Test fixtures: switch the signing and key-generation calls to a permitted algorithm, or at least to 3072-bit RSA, when step 1 lands. Keep the RS512 negative tests, which only check that a different algorithm is rejected.
3. TLS fixture: regenerate the self-signed certificate with a P-384 key.
4. Confirm the findings by running the OIDC and TLS test suites after each change.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/vercel-marketplace-oidc.ts", "lines": [201, 206], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [313, 318], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [100, 100], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [116, 130], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [344, 344], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [384, 384], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [23, 24], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [55, 70], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [120, 120], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [31, 31], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [51, 58], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts", "lines": [70, 77], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/scraper/scrapeURL/engines/pdf/fire-pdf/cache-service.ts", "lines": [38, 41], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"}
]}
```