The repository is not ready for post-quantum cryptography. I found 10 uses of quantum-vulnerable public-key cryptography. All are RSA, and none use a post-quantum or hybrid algorithm.

**Production code**
- `apps/api/src/lib/vercel-marketplace-oidc.ts` line 201 verifies a Vercel OIDC JWT with `jwtVerify`, restricted to RS256 (RSA signature).
- `apps/api/src/lib/world-id.ts` line 313 verifies a World ID token with `jwtVerify`, restricted to RS256 (RSA signature).

**Test code**
- `apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts`:
  - Lines 100, 344 and 384 generate RSA key pairs for RS256 and RS512.
  - Line 130 signs a JWT with `SignJWT` and an RSA key.
- `apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts`:
  - Lines 23, 24 and 120 generate RSA key pairs.
  - Line 70 signs a JWT with an RSA key.
- `apps/api/src/lib/__tests__/world-id.test.ts`:
  - Line 31 generates an RSA key pair.
  - Line 58 signs a JWT with an RSA key.
- `apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts` lines 70–76 start a TLS server with a self-signed certificate. I didn't see the key type, so the algorithm is "unknown".

The only other cryptographic call I found is a SHA-256 digest in `cache-service.ts`. It is a hash, not public-key cryptography, so I left it out.

I couldn't run Bash in this session. I found these uses by searching the source with Grep and reading the relevant lines. The search patterns were wide, but another library or call style could still have been missed.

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