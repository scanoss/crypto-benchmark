The project uses no key exchange. Every public-key use I found is RSA, in JWT signing and verification, and none of it is P-384, RSA-3072, ML-KEM or ML-DSA. All of it is flagged. I haven't changed any files.

**Inventory**
- **Key exchange:** none found.
- **Signatures:** these are all `jose` (JWT) calls. Almost all are in test files, and the one production file is the Vercel OIDC verifier.
  - `apps/api/src/lib/vercel-marketplace-oidc.ts:201-206` verifies with `jwtVerify`, restricted to RS256.
  - `apps/api/src/lib/world-id.ts:313-318` verifies with `jwtVerify`, restricted to RS256.
  - The test files generate RS256 and RS512 key pairs and sign JWTs with them.
  - Some tests call `new SignJWT(...)` and set the algorithm in a later `setProtectedHeader` call. I marked those "unknown" because the call itself doesn't fix an algorithm.
- **Certificates:** `apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts:70-76` starts an HTTPS test server with a self-signed key and certificate. The inventory doesn't give the key type. I only saw `-----BEGIN PRIVATE KEY-----` and `-----BEGIN CERTIFICATE-----` markers at lines 11 and 40, so I recorded it as "unknown" and flagged it.
- **RSA key size:** the RS256 and RS512 names say nothing about the modulus. `generateKeyPair("RS256")` in `jose` defaults to 2048 bits, but I didn't confirm that in the code. RSA-2048 would not be RSA-3072 either way.

**Plan** (nothing done yet)
1. **Production verifiers:** these accept RS256 tokens from external issuers (Vercel, World ID), so we don't control the algorithm. Keep verifying RS256 for now and track the issuers' migration. Once they offer a post-quantum JWT algorithm, add it to the allowed list.
2. **Test fixtures:** move the tests that generate RS256 or RS512 keys to the same algorithm family the production code will accept. Do this after step 1, since they exist to exercise it.
3. **TLS fixture:** regenerate the self-signed certificate as P-384 if the test still passes with it. Confirm the current key type first.
4. **Guardrail:** add a lint or CI check that fails on any new public-key algorithm outside the allowed set.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[116,119],"algorithm":"unknown","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[386,386],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[55,59],"algorithm":"unknown","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[126,126],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[51,51],"algorithm":"unknown","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[52,52],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts","lines":[70,76],"algorithm":"unknown","what":"certificate","verdict":"flagged"}
]}
```