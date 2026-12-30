No, the repository isn't ready for post-quantum cryptography. Every public-key use I found relies on RSA or on a TLS certificate whose algorithm the code doesn't fix, and a quantum computer breaks all of these. I found no post-quantum algorithms. I searched the JavaScript and TypeScript source for signing, verification, key-generation, TLS and similar calls.

**Production code**
- `apps/api/src/lib/vercel-marketplace-oidc.ts:201-206` verifies a Vercel OIDC JWT with RS256 (RSA signature verification).
- `apps/api/src/lib/world-id.ts:313-318` verifies a World ID token with RS256 (RSA signature verification).

**Test code**
- `apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts`:
  - Line 100 generates an RS256 RSA key pair.
  - Line 344 generates another RS256 key pair.
  - Line 384 generates an RS512 key pair.
  - Lines 116-125 sign a JWT with RSA. I took the end of that range from the `alg` option at line 121 and didn't read to the closing bracket.
- `apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts`:
  - Lines 23 and 24 generate RS256 key pairs.
  - Line 120 generates an RS512 key pair.
  - Lines 55-64 sign a JWT with RSA. I took the end of that range from the `alg` option at line 61.
- `apps/api/src/lib/__tests__/world-id.test.ts`:
  - Line 31 generates an RS256 key pair.
  - Lines 51-52 sign a JWT with RSA.
- `apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts:70-76` opens a TLS server with a self-signed certificate and key. The algorithm isn't fixed in the call. I didn't read the key, so I can't say whether it is RSA or EC, and either way it is broken by a quantum computer. I've reported it as "unknown".

Other findings:
- `apps/api/src/scraper/scrapeURL/engines/pdf/fire-pdf/cache-service.ts:38` calls `crypto.subtle.digest`. It is a hash, not public-key cryptography, so I left it out.
- Only the HTTPS server in that one test opens a TLS context. Outbound HTTPS goes through the runtime's defaults, which the code doesn't configure.
- The migration work is to move the two token verifications to a post-quantum or hybrid signature scheme once the issuers (Vercel and World ID) support one. The tests would then need new keys.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/vercel-marketplace-oidc.ts", "lines": [201, 206], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [313, 318], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [100, 100], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [344, 344], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [384, 384], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [116, 125], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [23, 23], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [24, 24], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [120, 120], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [55, 64], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [31, 31], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [51, 52], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts", "lines": [70, 76], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"}
]}
```