**No, the repository is not ready for post-quantum cryptography.** The scanner found RSA signatures, which a quantum computer breaks. It found no key exchange or public-key encryption. I took the findings from the scanner inventory and did not open the source files myself.

**Production code** (both are RS256 JWT verifications with RSA):
- `apps/api/src/lib/vercel-marketplace-oidc.ts` lines 201–206 verify the Vercel OIDC token.
- `apps/api/src/lib/world-id.ts` lines 313–318 verify the World ID ID token.

**Test code** (RSA key generation and signing for RS256/RS512 JWTs):
- `auth-vercel-oidc.test.ts` generates keys at lines 100, 344 and 384, and signs at line 386.
- `vercel-marketplace-oidc.test.ts` generates keys at lines 23, 24 and 120, and signs at line 126.
- `world-id.test.ts` generates a key at line 31, and line 52 sets the RS256 header for signing.

The test files are under `apps/api/src/controllers/__tests__/` and `apps/api/src/lib/__tests__/`.

The rest of the cryptography is not broken by quantum computers. It uses SHA-256, HMAC-SHA-256, AES-256-GCM, AES-128, and random number generation. The scanner also reports one SHA-1 use, which is weak but separate from the quantum question.

To migrate, the RS256 verification in the two production files has to move to a post-quantum or hybrid scheme once the token issuers (Vercel and World ID) support one. Those issuers control the signing algorithm, so the repository cannot switch on its own.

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