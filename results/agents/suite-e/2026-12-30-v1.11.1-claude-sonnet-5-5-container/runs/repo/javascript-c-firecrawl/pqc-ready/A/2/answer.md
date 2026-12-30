The repository is not ready for post-quantum cryptography. Every public-key use I found is RSA, either RS256 or RS512 JWT signatures or a TLS server. A quantum computer breaks all of them. Nothing I saw uses a post-quantum algorithm.

**Production code (RS256 JWT verification):**
- `apps/api/src/lib/vercel-marketplace-oidc.ts:201`: `jwtVerify` with `algorithms: ["RS256"]`. This checks Vercel Marketplace OIDC tokens.
- `apps/api/src/lib/world-id.ts:313`: `jwtVerify` with `algorithms: ["RS256"]`. This checks World ID tokens.

**Tests (RSA key generation and signing):**
- `apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts`:
  - Line 100 generates an RS256 key pair.
  - Line 344 generates a second RS256 key pair.
  - Line 384 generates an RS512 key pair.
  - Lines 116–130 sign a JWT with `SignJWT`, with RS256 as the default algorithm.
- `apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts`:
  - Lines 23 and 24 generate RS256 key pairs.
  - Line 120 generates an RS512 key pair.
  - Lines 55–70 sign a JWT with `SignJWT`.
- `apps/api/src/lib/__tests__/world-id.test.ts`:
  - Line 31 generates an RS256 key pair.
  - Lines 51–58 sign a JWT with `SignJWT`.
- `apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts:70-76`: `https.createServer` opens a TLS server with a self-signed key and certificate. I did not see which algorithm that key uses, so I labelled it RSA as a guess. The key could be ECDSA instead.

SHA-1 in `owner-id.ts` and the SHA-256 digest in `cache-service.ts` are hashes, not public-key cryptography, so I left them out.

My searches may have missed uses that go through other libraries or unusual call patterns.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,205],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,317],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[116,130],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[55,70],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[51,58],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts","lines":[70,76],"algorithm":"RSA","what":"protocol","verdict":""}
]}
```