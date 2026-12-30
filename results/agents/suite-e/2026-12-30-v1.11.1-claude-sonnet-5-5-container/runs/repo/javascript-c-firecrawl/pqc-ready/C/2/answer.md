**The repository is not ready for post-quantum cryptography.** Its only quantum-vulnerable public-key use is RSA (RS256 and RS512) JWT signing and verification through `jose`. I found no ECDSA, ECDH, X25519, DH or RSA encryption.

The inventory flags 17 vulnerable findings, all in tests. Its findings come in pairs: one for the signature and one for the key it generates. I merged each pair into one claim. The inventory missed the two production verification calls, so I found those by grep and read the lines in each file.

**Production code (RSA verification, RS256 only):**
- `apps/api/src/lib/vercel-marketplace-oidc.ts:201-207`: `jwtVerify` of a Vercel Marketplace OIDC token, restricted to `RS256`.
- `apps/api/src/lib/world-id.ts:313-318`: `jwtVerify` of a World ID id-token, restricted to `RS256`. The keys come from a remote JWKS (JSON Web Key Set).

**Tests (RSA key generation and signing for fixtures):**
- `apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts`:
  - line 100: RS256 key pair.
  - line 344: RS256 key pair.
  - line 384: RS512 key pair.
  - line 386: RS512 signing.
- `apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts`:
  - lines 23 and 24: RS256 key pairs.
  - line 120: RS512 key pair.
  - line 126: RS512 signing.
- `apps/api/src/lib/__tests__/world-id.test.ts`:
  - line 31: RS256 key pair.
  - line 52: RS256 signing.

**Migration impact:**
- Both production verifiers hard-code `RS256`, so they depend on the external identity providers (Vercel and World ID) moving to post-quantum signatures. The migration is mostly waiting for those providers and then changing the allowed algorithms.
- The tests will need updating at the same time.
- The other findings are symmetric or hash primitives, which are not broken by a quantum computer: AES, HMAC-SHA-256, SHA-256 and random-number generation. SHA-1 and AES-ECB appear once each. They are weak classically, but that is a separate question from quantum risk.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,207],"algorithm":"RSA","what":"signature","verdict":""},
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