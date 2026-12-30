**Is it ready for post-quantum cryptography? Not fully.** The only quantum-vulnerable public-key use is RSA (RS256/RS512) JWT signing and verification, used with the `jose` library. I found no ECDSA, ECDH, X25519, DH or RSA encryption.

I searched the project's own code, test files included, and cross-checked the scanner inventory against a text search. The inventory has 303 findings. I pulled the vulnerable and signature subsets in full, and the rest are hashes, HMAC and random-number generation. The hashes and HMAC are not broken by a quantum computer.

**Production code (2 uses):**
- `apps/api/src/lib/vercel-marketplace-oidc.ts:201-206`: `jwtVerify` verifies a Vercel OIDC token with RS256. This is reachable from `authenticateUser`.
- `apps/api/src/lib/world-id.ts:313-318`: `jwtVerify` verifies a World ID token with RS256. The keys come from a remote JWKS.

Both are verify-only. The tokens are signed by third parties (Vercel and World ID), so migrating them depends on those issuers moving to post-quantum signatures.

**Test code (RSA key generation and signing for fixtures):**
- `apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts`: lines 100, 344 (RS256 key generation) and 384 (RS512 key generation). Line 386 signs with RS512, and lines 116-119 are a `SignJWT` call.
- `apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts`: lines 23 and 24 (RS256 key generation), line 120 (RS512 key generation), line 126 (RS512 signing), and lines 55-59 (`SignJWT`).
- `apps/api/src/lib/__tests__/world-id.test.ts`: line 31 (RS256 key generation), line 51 (`SignJWT`) and line 52 (RS256 header).

I did not list the `SignJWT` calls (`auth-vercel-oidc.test.ts:116-119`, `vercel-marketplace-oidc.test.ts:55-59`, `world-id.test.ts:51`) as claims. The scanner doesn't fix an algorithm for them, and the algorithm is already counted on the key-generation and signing lines. The scanner's separate "private key" findings on the key-generation lines are the same calls, so I counted each call once.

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