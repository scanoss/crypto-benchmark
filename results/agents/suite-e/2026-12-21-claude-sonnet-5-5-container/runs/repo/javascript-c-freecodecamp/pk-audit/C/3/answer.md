I found no public-key cryptography in this repository, so nothing is flagged. I only read the scanner's inventory and did not open the source files myself. I changed no files.

**Inventory (54 findings, all project code):**
- **Key exchange:** none.
- **Certificates:** none.
- **Signatures:** the only signature-like calls are `jsonwebtoken` `sign` and `verify` calls (36 in all) that use a shared string secret (`JWT_SECRET`). The scanner reports these as HMAC-SHA-256, which is `jsonwebtoken`'s default (HS256) when the call names no algorithm. This is symmetric, not public-key, so none of these calls is flagged. I marked them all "allowed".
- **Other crypto, not claimed:**
  - `jwt.decode` calls, which do no cryptography.
  - Random-number generation: `randomUUID`, `randomBytes` and `getRandomValues`.
  - SHA-256 hashing in `drip-campaign.ts` and `utils/index.ts`.
  - One MD5 content digest in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`. It is a hash, not a public-key algorithm, and the scanner marks it unreachable. MD5 is weak, but it is outside what you asked me to flag.

**Plan (nothing changed yet):**
1. Treat the HS256 JWTs as out of scope for the public-key migration. Symmetric HMAC-SHA-256 is not broken by quantum attacks. Make sure `JWT_SECRET` is at least 256 bits.
2. Pin `algorithms: ['HS256']` in every `jwt.verify` call. This guards against algorithm confusion and keeps tokens from silently moving to RSA or ECDSA later.
3. If the JWTs ever move to asymmetric signing, use ML-DSA, or P-384 or RSA-3072 as a transition step, instead of RS256 with a smaller key or ES256 (P-256).
4. Optionally replace MD5 in the Gatsby plugin with SHA-256.
5. Check the TLS terminator and the Auth0 integration outside this repository, since the code here shows no key exchange or certificate handling.

```json
{"claims": [
{"component":"","file":"api/src/exam-environment/routes/exam-environment.test.ts","lines":[1690,1693],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/exam-environment/routes/exam-environment.ts","lines":[143,143],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.test.ts","lines":[54,54],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.test.ts","lines":[111,114],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.test.ts","lines":[139,142],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.test.ts","lines":[168,171],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.test.ts","lines":[200,203],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.test.ts","lines":[227,230],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.test.ts","lines":[256,259],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.test.ts","lines":[293,296],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.test.ts","lines":[316,319],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.test.ts","lines":[339,342],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.test.ts","lines":[366,369],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.test.ts","lines":[394,397],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.test.ts","lines":[426,426],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.test.ts","lines":[479,482],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.test.ts","lines":[565,568],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.test.ts","lines":[608,611],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.test.ts","lines":[625,628],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.ts","lines":[48,48],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.ts","lines":[93,93],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.ts","lines":[153,153],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/routes/protected/challenge.ts","lines":[1036,1036],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/routes/protected/user.test.ts","lines":[1287,1287],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/routes/protected/user.test.ts","lines":[1288,1288],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/routes/protected/user.test.ts","lines":[2308,2308],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/routes/protected/user.test.ts","lines":[2311,2311],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/routes/protected/user.test.ts","lines":[2383,2383],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/routes/protected/user.test.ts","lines":[2386,2386],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/routes/protected/user.ts","lines":[762,765],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/routes/protected/user.ts","lines":[1011,1014],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/utils/redirection.test.ts","lines":[33,36],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/utils/redirection.test.ts","lines":[49,52],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/utils/redirection.test.ts","lines":[62,65],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/utils/redirection.ts","lines":[25,25],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/utils/tokens.ts","lines":[13,13],"algorithm":"HMAC","what":"signature","verdict":"allowed"}
]}
```