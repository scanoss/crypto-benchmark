**The repository is not ready for post-quantum cryptography.** Every quantum-vulnerable use I found is RSA, specifically RS256 and RS512 (RSASSA-PKCS1-v1_5) through the `jose` library. I found no ECDSA, ECDH, DH or key-exchange uses. The remaining crypto is quantum-tolerant: AES-256-GCM, SHA-256 and HMAC-SHA-256.

**Production code (2 uses).** Both verify externally issued RS256 JWTs, so migrating them depends on the token issuers:
- `apps/api/src/lib/vercel-marketplace-oidc.ts` lines 201-206 verify the Vercel OIDC token with `jwtVerify` pinned to RS256.
- `apps/api/src/lib/world-id.ts` lines 313-318 verify the World ID ID token with `jwtVerify` pinned to RS256.

**Public-key loading (2 uses).** These parse the issuers' RSA public keys from JWKS:
- `apps/api/src/lib/vercel-marketplace-oidc.ts` line 114, `createLocalJWKSet`.
- `apps/api/src/lib/world-id.ts` line 207, `createRemoteJWKSet`.
- I did not open the files, so the algorithm of the loaded keys is inferred from the RS256 verification that uses them.

**Test code (RSA key generation and signing for fixtures).** These need updating only when the algorithm is changed:
- `apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts`:
  - Generates RSA keys at lines 100, 344 and 384.
  - Exports public keys to JWK at lines 101 and 345-349.
  - Signs with RS512 at line 386.
- `apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts`:
  - Generates RSA keys at lines 23, 24 and 120.
  - Exports public keys to JWK at lines 25-29 and 30.
  - Signs with RS512 at line 126.
- `apps/api/src/lib/__tests__/world-id.test.ts`:
  - Generates an RSA key at line 31.
  - Exports a public key to JWK at line 33.
  - Signs an RS256 JWT at lines 51-52.

I left out the `SignJWT` constructors in the first two test files because the algorithm there is set elsewhere, and the `exportJWK` call at line 346 of `auth-vercel-oidc.test.ts` because it repeats lines 345-349.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[114,114],"algorithm":"RSA","what":"key","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[207,207],"algorithm":"RSA","what":"key","verdict":"vulnerable"},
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
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[51,52],"algorithm":"RSA","what":"signature","verdict":"vulnerable"}
]}
```