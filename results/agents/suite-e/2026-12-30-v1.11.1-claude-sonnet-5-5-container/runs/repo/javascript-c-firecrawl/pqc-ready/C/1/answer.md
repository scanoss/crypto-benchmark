**No, the repository is not ready for post-quantum cryptography.** Every quantum-vulnerable use I found is RSA, used for JWT signatures (RS256 and RS512).

- **Production code:** it verifies RS256-signed JWTs with `jose` in two places. The scanner did not flag these. I found them by searching the source and reading the calls.
  - Vercel Marketplace OIDC tokens: `apps/api/src/lib/vercel-marketplace-oidc.ts`, lines 201–206.
  - World ID ID tokens: `apps/api/src/lib/world-id.ts`, lines 313–318.
- **Tests:** they generate RSA key pairs and sign tokens with RS256 and RS512. The scanner flagged these, and they exercise the production verifiers above.
  - `auth-vercel-oidc.test.ts`: lines 100, 344, 384 and 386.
  - `vercel-marketplace-oidc.test.ts`: lines 23, 24, 120 and 126.
  - `world-id.test.ts`: lines 31 and 52.

The other findings (SHA-256, HMAC-SHA-256, AES-GCM and random-number generation) are not broken by a quantum computer, so I left them out. The scanner reports no ECDSA, ECDH, DH or X25519 use. Migrating means moving the token issuers and verifiers off RSA. The tests will need to change with them.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[386,386],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[126,126],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[52,52],"algorithm":"RSA","what":"signature","verdict":""}
]}
```