I only have the scanner's inventory, so I haven't opened any source files. All the claims below come from it. The scope was the project's own JS/TS, tests included. No findings came from dependencies.

**Inventory**
- **Key exchange:** none found. No ECDH, DH, X25519 or ML-KEM calls.
- **Signatures:** every one is RSA through `jose`, with RS256 (RSASSA-PKCS1-v1_5 with SHA-256) or RS512 (the same with SHA-512). They sit in tests and in two verifiers:
  - `vercel-marketplace-oidc.ts`, line 201, calls `jwtVerify` with `algorithms: ["RS256"]`.
  - `world-id.ts`, line 313, does the same.
- **Key generation:** `generateKeyPair("RS256")` and `generateKeyPair("RS512")` in the three test files. I also report `exportJWK` on the public keys.
- **Certificate and TLS:** `scrape-skip-tls.test.ts`, lines 70–76, starts an `https.createServer` with a self-signed key and certificate. The scanner doesn't report the key algorithm.
- **Out of scope:** AES-GCM, HMAC, SHA-256 and the random-number findings aren't public-key algorithms. I left them out.

**Flagging**
- Every RSA use is flagged. `jose` generates a 2048-bit RSA key by default, and I didn't see a modulus length set anywhere. 2048 is below the RSA-3072 allowance, and RSA is quantum-vulnerable anyway.
- The verifiers (`jwtVerify`) are flagged as RSA because the algorithm is pinned to RS256. The key size comes from the remote JWKS, so I couldn't see it.
- The self-signed certificate is flagged because its algorithm isn't visible. I can't confirm it is P-384 or RSA-3072.
- Nothing is marked allowed. No P-384, RSA-3072, ML-KEM or ML-DSA use appears.
- The `SignJWT` calls don't fix an algorithm themselves. The test files set it as RS256 elsewhere, so I report them as RSA.
- I didn't report the `sign()` helper calls or `setProtectedHeader` as separate uses. They repeat the key generation and `SignJWT` calls above.

**Plan (nothing changed yet)**
1. **Production verifiers:**
   - Decide with the Vercel and World ID issuers whether they can offer ML-DSA or ES384 tokens.
   - Until they can, keep RS256 verification and document it as an external dependency.
   - Make `algorithms` configurable so a new algorithm can be added without a code change.
2. **Tests:**
   - Switch the key generation to ES384 (P-384) for now, and to ML-DSA once `jose` supports it.
   - Where an RSA test needs a real key, use a 3072-bit modulus.
   - Keep one RS256 case for the verifier tests.
3. **TLS fixture:** regenerate the self-signed certificate with a P-384 key, and record the algorithm in the test.
4. **Key exchange:** none exists today. Require ML-KEM hybrids for any new TLS or key-exchange setup.
5. **Check:** rerun the inventory after each step and confirm no flagged findings remain.

```json
{"claims": [
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[101,101],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[116,119],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[346,346],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[26,26],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[30,30],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[55,59],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[121,121],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[33,33],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[51,51],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts","lines":[70,76],"algorithm":"unknown","what":"certificate","verdict":"flagged"}
]}
```