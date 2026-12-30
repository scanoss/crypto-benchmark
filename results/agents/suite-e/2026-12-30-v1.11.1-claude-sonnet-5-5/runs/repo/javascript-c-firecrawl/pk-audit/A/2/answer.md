I found 12 public-key uses and flagged all of them. Each is RSA, and none is P-384, RSA-3072, ML-KEM or ML-DSA. This was a read-only audit, so I changed nothing. The searches were grep-style, so a use that none of my patterns match could be missing.

**Inventory**
- **Signature verification (production):** `jwtVerify` with RS256 in `apps/api/src/lib/vercel-marketplace-oidc.ts` (line 201) and `apps/api/src/lib/world-id.ts` (line 313). The RSA key size comes from the remote JWKS, so the code does not fix it.
- **Key generation (tests):** `generateKeyPair("RS256")` or `("RS512")` in three test files. The code doesn't set a modulus length. I'm treating RSA of unspecified size as flagged because it can't be shown to be RSA-3072.
- **Signing (tests):** `SignJWT(...).sign()` with those RSA keys in the same three test files.
- **TLS (test):** `https.createServer` with a self-signed key and certificate in `scrape-skip-tls.test.ts`. The algorithm of the fixture key isn't visible at the call, so I marked it "unknown" and flagged it. I did not open the `SELF_SIGNED_KEY` definition.
- **Key exchange:** I found no direct use, such as ECDH, DH or X25519.
- **Not reported:** HMAC-SHA256, SHA-256, SHA-1, and AES with GCM, CBC and ECB. They aren't public-key algorithms, so they fall outside your flag rule. The AES-128-ECB use in `keyless-signup-link.ts` is weak, but it is symmetric.

**Plan (nothing changed yet)**
1. Move the two JWT verifiers off RS256. The catch is that Vercel and the World ID issuer choose the signing algorithm. We can only change what we accept (`algorithms`) once they publish an allowed alternative. Until then, record this as an external dependency and accept the RSA risk.
2. Change the test key generation to match whatever the verifiers accept. The three test files then need to be updated together with the verifiers.
3. Confirm the algorithm of the self-signed TLS fixture, and regenerate it as P-384 if it isn't already.
4. Add a CI check that flags new public-key calls.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/vercel-marketplace-oidc.ts", "lines": [201, 206], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [313, 318], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [100, 100], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [344, 344], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [384, 384], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [116, 130], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [23, 23], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [24, 24], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [120, 120], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [55, 70], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [31, 31], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [51, 58], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts", "lines": [70, 76], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```