The repository is not ready for post-quantum cryptography. Every quantum-vulnerable use I found is RSA, used for signing or verifying JWTs (RS256/RS512), or a TLS server in a test. I found no post-quantum algorithms anywhere.

- **Production code:** `apps/api/src/lib/vercel-marketplace-oidc.ts:201` verifies a JWT with `jwtVerify`. The key comes from Vercel's remote JWKS, so the algorithm is set by the token and key rather than the call. The RSA claim there is my inference from the tests, which use RS256.
- **Production code:** `apps/api/src/lib/world-id.ts:313` verifies a World ID token against the issuer's JWKS. The call at line 207 only creates the JWKS resolver and performs no cryptographic operation, so I did not report it.
- **Tests:** three test files generate RS256 or RS512 key pairs, export the public key as a JWK, and sign JWTs with the private key. In the claims, I used the start line of each `SignJWT` through the `.sign(...)` line.
- **Tests:** `apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts:70` opens an HTTPS server. Its TLS key exchange is quantum-vulnerable, but the algorithm isn't fixed in the call, so I reported it as "unknown".

I could not read the files to confirm the exact end lines of the multi-line calls. I took the line numbers from the search results. The end lines of the `SignJWT` chains and the `createServer` call are therefore approximate.

SHA-256 in `cache-service.ts:38` is a hash and is not broken by a quantum computer, so I left it out.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,201],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,313],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[116,130],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[55,70],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[51,58],"algorithm":"RSA","what":"signature","verdict":"vulnerable"},
{"component":"","file":"apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts","lines":[70,70],"algorithm":"unknown","what":"protocol","verdict":"vulnerable"}
]}
```