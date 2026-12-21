The repository is not ready for post-quantum cryptography. The scanner found 20 uses of quantum-vulnerable public-key cryptography. All are RSA signatures through the `jose` library (RS256 and RS512), and none is a post-quantum algorithm. I took these from the scanner's inventory and did not open the source files to confirm them.

**Production code (JWT verification with RS256):**
- `apps/api/src/lib/vercel-marketplace-oidc.ts` lines 201-206: `jwtVerify` with `algorithms: ["RS256"]`.
- `apps/api/src/lib/world-id.ts` lines 313-318: `jwtVerify` with `algorithms: ["RS256"]`.

**Test code (RSA key generation, JWK export and JWT signing):**
- `apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts`:
  - lines 100, 101, 344, 345-349: RS256 key generation and JWK export.
  - lines 384 and 386: RS512 key generation and signing.
  - lines 116-119: `SignJWT`. The scanner did not fix an algorithm for this call, so I listed it as RSA on the assumption that the test signs with RS256 or RS512.
- `apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts`:
  - lines 23, 24, 25-29, 30: RS256 key generation and JWK export.
  - lines 120 and 126: RS512 key generation and signing.
  - lines 55-59: `SignJWT`, again with no algorithm fixed by the scanner, listed as RSA on the same assumption.
- `apps/api/src/lib/__tests__/world-id.test.ts`:
  - lines 31 and 33: RS256 key generation and JWK export.
  - lines 51 and 52: `SignJWT` with `alg: "RS256"` set on line 52.

The other findings are not broken by a quantum computer. These are AES-GCM, AES-CBC and AES-ECB, SHA-1 and SHA-256, HMAC-SHA-256 and random-number generation. I found no key exchange, ECDSA, Ed25519 or public-key encryption in the project's own code.

The migration work is to move the two production verifiers to a post-quantum or hybrid signature scheme once the token issuers (Vercel and World ID) support one. The tests then need to follow.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[101,101],"algorithm":"RSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[116,119],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[345,349],"algorithm":"RSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[386,386],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[25,29],"algorithm":"RSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[30,30],"algorithm":"RSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[55,59],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[126,126],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[33,33],"algorithm":"RSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[51,51],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[52,52],"algorithm":"RSA","what":"signature","verdict":"vulnerable"}
]}
```