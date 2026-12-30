**The repository is not ready for post-quantum cryptography.** Every quantum-vulnerable use I found is RSA, and all of it is JWT signing or verification with RS256 or RS512. The repository also has one TLS server whose certificate and key are fixtures in a test file. I did not check where that certificate's key algorithm comes from, so I report it as unknown.

Paths below are relative to `apps/api/src/`.

**Production code (RSA signature verification):**
- `lib/vercel-marketplace-oidc.ts:201-206`: `jwtVerify` with `algorithms: ["RS256"]`, checking Vercel OIDC tokens.
- `lib/world-id.ts:313-318`: `jwtVerify` with `algorithms: ["RS256"]`, checking World ID ID tokens.

**Test code (RSA key generation and signing):**
- `controllers/__tests__/auth-vercel-oidc.test.ts`: `generateKeyPair` at lines 100, 344 (RS256) and 384 (RS512), and a `SignJWT` signature at lines 116-130.
- `lib/__tests__/vercel-marketplace-oidc.test.ts`: `generateKeyPair` at lines 23, 24 (RS256) and 120 (RS512), and a `SignJWT` signature at lines 55-70.
- `lib/__tests__/world-id.test.ts`: `generateKeyPair` at line 31 and a `SignJWT` signature at lines 51-58.

**Test code (TLS server):**
- `__tests__/snips/v2/scrape-skip-tls.test.ts:70-76`: `https.createServer` with a fixture key and certificate, so it opens a TLS context.

**Not counted:**
- `scraper/scrapeURL/engines/pdf/fire-pdf/cache-service.ts:38` uses `crypto.subtle.digest`. That is a hash, which a quantum computer does not break in the same way.
- Other `jwks` references only fetch or cache key sets and perform no cryptographic operation.

No post-quantum algorithms (ML-KEM, ML-DSA and so on) appear anywhere. I found no ECDSA, ECDH, DH or direct Node `crypto` sign, verify or key-exchange calls. My searches were pattern-based, so a use that none of my patterns match could be missing.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/vercel-marketplace-oidc.ts", "lines": [201, 206], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [313, 318], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [100, 100], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [344, 344], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [384, 384], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [116, 130], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [23, 23], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [24, 24], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [120, 120], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [55, 70], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [31, 31], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [51, 58], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts", "lines": [70, 76], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"}
]}
```