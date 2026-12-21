**No, the repository is not ready for post-quantum cryptography.** The only quantum-vulnerable public-key use is RSA, through JWT signatures with the `jose` library (RS256 and RS512). The scanner found no ECDSA, ECDH, DH, X25519 or other key-exchange use.

- **Production code:** two places verify RS256 JWTs. They check Vercel marketplace OIDC tokens and World ID ID tokens. A quantum computer can break RSA, so an attacker could forge these tokens.
- **Test code:** the tests generate RSA key pairs, export the public keys as JWKs, and sign tokens with RS256 and RS512. They are not production paths, but they show the same RSA dependency.
- **Not counted:** the `new SignJWT(...)` constructor calls in the tests carry no algorithm of their own. I left them out, except the World ID test line 52 and the two `sign({ alg: "RS512" ... })` calls, which name the algorithm.

Production:
- `apps/api/src/lib/vercel-marketplace-oidc.ts` lines 201–206: `jwtVerify`, RS256.
- `apps/api/src/lib/world-id.ts` lines 313–318: `jwtVerify`, RS256.

Tests:
- `apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts`: key generation at lines 100, 344 and 384, JWK exports at lines 101 and 345–349, and a signing call at line 386.
- `apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts`: key generation at lines 23, 24 and 120, JWK exports at lines 25–29 and 30, and a signing call at line 126.
- `apps/api/src/lib/__tests__/world-id.test.ts`: key generation at line 31, JWK export at line 33, and signing with RS256 at line 52.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[101,101],"algorithm":"RSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[345,349],"algorithm":"RSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[386,386],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[25,29],"algorithm":"RSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[30,30],"algorithm":"RSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[126,126],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[33,33],"algorithm":"RSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[52,52],"algorithm":"RSA","what":"signature","verdict":"vulnerable"}
]}
```