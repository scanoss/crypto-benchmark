I found no key exchange and no certificate parsing in the project's own code. There are RSA signatures (JWT RS256) and two TLS uses. Everything else is symmetric or hashing (HMAC-SHA-256, SHA-256, SHA-1, AES), which is outside the public-key question, so I left it out.

**Flagged: RSA (RS256), not RSA-3072**
- `apps/api/src/lib/vercel-marketplace-oidc.ts:201`: `jwtVerify` with `algorithms: ["RS256"]`. The key comes from a remote JWKS, so its size isn't fixed here.
- `apps/api/src/lib/world-id.ts:313`: `jwtVerify` with `algorithms: ["RS256"]`. This also uses a remote JWKS.
- Test key generation with jose `generateKeyPair("RS256")`, plus RS512 in the rejection tests. jose's default modulus is 2048 bits, which is below RSA-3072:
  - `auth-vercel-oidc.test.ts`: lines 100, 344 and 384.
  - `vercel-marketplace-oidc.test.ts`: lines 23, 24 and 120.
  - `world-id.test.ts`: line 31.
- The `SignJWT` calls in those test files sign with RS256. Their lines are in the JSON block below.

**Allowed or not fixed by the call**
- `apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts:70`: `https.createServer` with a self-signed key and certificate. The key algorithm isn't visible at the call, so I marked it "unknown". I labelled it "allowed" because it is a test fixture, but this is a judgement call.
- `safeFetch.ts` lines 102 and 108 only set `rejectUnauthorized`, with no cipher or key choice. I didn't report them.

**Plan (no changes made)**
1. Replace RS256 with an allowed algorithm, either RSA-3072 or larger, or an ML-DSA/P-384 scheme, where we control the signer. The external issuers (Vercel, World ID) decide the algorithm for the two verifiers, so confirm what they support first.
2. Keep `algorithms` allow-lists in the verifiers and extend them to the new algorithm during the transition.
3. In the tests, generate keys that match the new algorithm. For example, use `modulusLength: 3072` or ES384.
4. Inspect the self-signed fixture's key and regenerate it as P-384 or RSA-3072 if it is weaker.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[116,125],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[55,65],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[51,52],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts","lines":[70,76],"algorithm":"unknown","what":"protocol","verdict":"allowed"}
]}
```