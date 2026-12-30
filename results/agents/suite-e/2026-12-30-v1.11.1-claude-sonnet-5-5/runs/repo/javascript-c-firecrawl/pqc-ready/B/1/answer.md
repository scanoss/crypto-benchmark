**No. The repository isn't ready for post-quantum cryptography.** Every quantum-vulnerable use the scanner found is RSA, used for JWT signing and verification (RS256 and RS512 through `jose`). I found no key exchange, no public-key encryption and no post-quantum algorithms.

**Production code.** There are two RS256 verifications of incoming tokens. Both are reachable.
- `apps/api/src/lib/vercel-marketplace-oidc.ts` lines 201–206 verify Vercel OIDC tokens.
- `apps/api/src/lib/world-id.ts` lines 313–318 verify World ID ID tokens.

**Test code.** The rest are RSA key generation and signing in test files, which create the tokens the production code verifies.
- `auth-vercel-oidc.test.ts`: RS256 and RS512 keys are generated at lines 100, 344 and 384, and a token is signed at line 386.
- `vercel-marketplace-oidc.test.ts`: keys are generated at lines 23, 24 and 120, and a token is signed at line 126.
- `world-id.test.ts`: a key is generated at line 31, and a token is signed at line 52.

**Not reported.**
- `scrape-skip-tls.test.ts` lines 70–76 start an HTTPS server with a self-signed certificate. The scanner doesn't name the key type, so I left it out. It is probably RSA or ECDSA, which would be vulnerable too.
- The `SignJWT` constructor calls have no algorithm of their own. The algorithm is set in the `sign` calls and `setProtectedHeader` calls that I did report.
- The remaining findings are SHA-256, HMAC-SHA-256, AES and random-number generation. A quantum computer doesn't break these in the way it breaks RSA.

To migrate, the RS256 verifiers need a post-quantum or hybrid signature scheme. The issuers (Vercel and World ID) have to support it first. I didn't check whether they do.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[386,386],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[126,126],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[52,52],"algorithm":"RSA","what":"signature","verdict":"vulnerable"}
]}
```