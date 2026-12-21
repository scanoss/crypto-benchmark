**No, the repository is not ready for post-quantum cryptography.** The inventory shows 22 findings that a quantum computer breaks. All of them are RSA (RS256 and RS512 JWT signatures) through the `jose` library. I counted each generate, export or sign call once, which gives 18 uses.

All of them are in test files:
- `apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts`
- `apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts`
- `apps/api/src/lib/__tests__/world-id.test.ts`

They generate RSA key pairs, export the public keys as JWKs, and sign tokens. They suggest the application verifies RSA-signed tokens (Vercel OIDC and World ID), but the inventory shows no verification call in non-test code.

The rest of the inventory is not affected by quantum attacks:
- AES-128 and AES-256-GCM, which are symmetric ciphers.
- SHA-1 and SHA-256, which are hashes.
- HMAC-SHA-256.
- Random number generation (CSPRNG).

I found no key exchange, ECDSA, Ed25519, DH or public-key encryption.

I could not confirm the production code paths. The scanner may have missed token verification or key loading in non-test code. I also left out `world-id.test.ts` line 52, a `setProtectedHeader({alg: "RS256"})` call. It sets a header and doesn't perform the operation itself.

```json
{"claims": [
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
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[33,33],"algorithm":"RSA","what":"key","verdict":"vulnerable"}
]}
```