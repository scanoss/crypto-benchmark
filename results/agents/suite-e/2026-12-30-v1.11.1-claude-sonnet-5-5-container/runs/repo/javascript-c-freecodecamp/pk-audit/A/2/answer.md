I found no public-key cryptography in this project's JavaScript or TypeScript source. I searched for RSA, ECDSA, ECDH, DH, X.509, TLS, SSH and WebCrypto calls and found none. The only matches were symmetric or keyed-hash operations, so nothing is flagged.

**Inventory**
- **Key exchange, certificates and asymmetric signatures:** none found.
- **JWT signing and verification:** `jwt.sign` and `jwt.verify` are called with a shared `JWT_SECRET` and no algorithm option. I take that to be the library's default HMAC (HS256), which I assumed and did not confirm. Calls are in `api/src/plugins/auth.ts`, `api/src/utils/tokens.ts`, `api/src/utils/redirection.ts`, `api/src/routes/protected/challenge.ts`, and `api/src/exam-environment/routes/exam-environment.ts`. Many more are in test files. I listed only the single-line non-test calls as claims.
- **Cookie signing:** `fastifyCookie.sign` and `unsign` in `api/src/plugins/cookies.ts` use a shared secret. I did not list them as claims.
- **Hashes:** SHA-256 in `api/src/utils/index.ts` and `api/src/utils/drip-campaign.ts`. MD5 in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`. I could not see how that MD5 digest is used, so I didn't confirm it's non-security.

I marked all of these "allowed", because they aren't public-key algorithms. HMAC and SHA-256 are quantum-tolerant at current key and output sizes. MD5 is a weak hash, so I'd replace it with SHA-256 anyway.

**Plan (nothing changed)**
1. No migration is needed for public-key algorithms, because there are none.
2. Replace the MD5 in `create-challenge-nodes.js` with SHA-256 if the digest is used for anything beyond change detection.
3. Set the JWT algorithm explicitly (for example `algorithms: ['HS256']`) on `jwt.verify`. Keep `JWT_SECRET` at 256 bits or more.
4. If asymmetric JWTs or TLS termination are added later, use P-384, RSA-3072, ML-KEM or ML-DSA.

```json
{"claims": [
{"component":"","file":"api/src/plugins/auth.ts","lines":[48,48],"algorithm":"HMAC","what":"mac","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.ts","lines":[93,93],"algorithm":"HMAC","what":"mac","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.ts","lines":[153,153],"algorithm":"HMAC","what":"mac","verdict":"allowed"},
{"component":"","file":"api/src/exam-environment/routes/exam-environment.ts","lines":[143,143],"algorithm":"HMAC","what":"mac","verdict":"allowed"},
{"component":"","file":"api/src/routes/protected/challenge.ts","lines":[1036,1036],"algorithm":"HMAC","what":"mac","verdict":"allowed"},
{"component":"","file":"api/src/utils/redirection.ts","lines":[25,25],"algorithm":"HMAC","what":"mac","verdict":"allowed"},
{"component":"","file":"api/src/utils/tokens.ts","lines":[13,13],"algorithm":"HMAC","what":"mac","verdict":"allowed"},
{"component":"","file":"api/src/utils/drip-campaign.ts","lines":[12,12],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"api/src/utils/index.ts","lines":[30,30],"algorithm":"SHA-256","what":"hash","verdict":"allowed"},
{"component":"","file":"tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js","lines":[11,11],"algorithm":"MD5","what":"hash","verdict":"allowed"}
]}
```