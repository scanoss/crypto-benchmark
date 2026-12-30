No, the repository isn't ready for post-quantum cryptography. The scanner found RSA signatures (RS256 and RS512 JWTs, through the `jose` library) and nothing else that a quantum computer breaks. I took the findings from the scanner inventory and didn't open the source files myself.

The scanner found no key exchange, ECDSA, ECDH, Ed25519 or DH. Its other findings are AES-GCM, AES-CBC/ECB, SHA-256, SHA-1, HMAC-SHA-256 and random-number generation. A quantum computer doesn't break those the way it breaks RSA.

**Production code (2 uses).** Both are RS256 JWT verification, and both are reachable.
- `apps/api/src/lib/vercel-marketplace-oidc.ts` lines 201–206 verify the Vercel OIDC token.
- `apps/api/src/lib/world-id.ts` lines 313–318 verify the World ID ID token.

Because these tokens are signed by external issuers, the repository can't migrate them alone. Vercel and World ID would have to move to a post-quantum signature scheme first.

**Test code (RSA key generation and JWT signing).** These are test fixtures that mimic the production tokens.
- `apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts`:
  - Lines 100, 344 and 384 generate RSA key pairs.
  - Lines 116–119 and 386 sign JWTs.
- `apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts`:
  - Lines 23, 24 and 120 generate RSA key pairs.
  - Lines 55–59 and 126 sign JWTs.
- `apps/api/src/lib/__tests__/world-id.test.ts`:
  - Line 31 generates an RSA key pair.
  - Lines 51–52 sign a JWT.

The inventory also lists the private-key objects created by the same `generateKeyPair` calls. They sit on the same lines as the key-generation claims, so I didn't claim them separately.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[116,119],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[386,386],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[55,59],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[126,126],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[51,52],"algorithm":"RSA","what":"signature","verdict":"vulnerable"}
]}
```