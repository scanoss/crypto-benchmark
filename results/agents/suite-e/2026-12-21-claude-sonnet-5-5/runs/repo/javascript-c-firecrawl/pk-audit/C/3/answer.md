I found no key exchange, certificates or TLS/SSH contexts in this project. The only public-key cryptography is RSA signing and verification through `jose`, and I flagged all of it.

**Findings**
- **RS256 and RS512:** The project generates RSA key pairs with `generateKeyPair("RS256")` and `generateKeyPair("RS512")`. It exports the public keys with `exportJWK`. It verifies tokens with `jwtVerify`, restricted to `RS256`.
- **Production code:** `apps/api/src/lib/vercel-marketplace-oidc.ts` and `apps/api/src/lib/world-id.ts` verify RS256 tokens. Most other findings are in test files.
- **Key size:** The scanner doesn't report an RSA modulus size. `jose` defaults to 2048 bits when none is given. I didn't confirm that in the code, so I treated all of it as not meeting the RSA-3072 rule.
- **SignJWT calls:** These (`auth-vercel-oidc.test.ts:116`, `vercel-marketplace-oidc.test.ts:55` and `world-id.test.ts:51`) don't name an algorithm on the call line, so I reported them as "unknown". I flagged them because the keys they sign with are RSA.
- **Not public-key:** AES-256-GCM, SHA-256, HMAC and random bytes aren't in scope for this rule. I left them out. I also left out the two `createRemoteJWKSet` and `createLocalJWKSet` calls, which load public keys but only wrap a key set.
- **Allowed:** Nothing in the inventory uses P-384, RSA-3072, ML-KEM or ML-DSA, so I have no "allowed" claims.

**Plan (nothing changed yet)**
1. Confirm the RSA key sizes in the production verifiers, which means checking what keys the Vercel and World ID issuers publish. Those keys come from the issuers, so we may not control them.
2. For the issuer-controlled verifiers (`vercel-marketplace-oidc.ts:201` and `world-id.ts:313`), keep RS256 for now. We can't move to ML-DSA until those issuers support it. Make the allowed algorithm list configurable so that new algorithms can be added later.
3. In the tests, switch `generateKeyPair` to a 3072-bit modulus (`modulusLength: 3072`) as an interim step. Once `jose` supports ML-DSA, move the tests to it.
4. Re-run the inventory to confirm the result.

```json
{"claims": [
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[101,101],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[116,119],"algorithm":"unknown","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[345,349],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[386,386],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[25,29],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[30,30],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[55,59],"algorithm":"unknown","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[121,121],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[126,126],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[33,33],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[51,52],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"flagged"}
]}
```