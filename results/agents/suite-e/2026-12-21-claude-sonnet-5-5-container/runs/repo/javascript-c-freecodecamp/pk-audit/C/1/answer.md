I found no public-key cryptography in this project, so nothing is flagged. I didn't open the source files. This rests on the scanner inventory alone, which lists 54 findings across 17 files.

- **Key exchange:** none found.
- **Certificates:** none found.
- **Public-key signatures:** none found.
- **Signature-category findings:** the scanner reports 12 `jsonwebtoken` `verify` calls. Each passes a shared string secret (`JWT_SECRET`, `secret` or `'wrong-secret'`), so they are symmetric HMAC checks, which I assume are HS256 by default (not confirmed in source). I list them as signature claims with verdict "allowed" because they are not public-key algorithms. Nine are in test files or the redirection helper, and some are marked unreachable by the scanner.
- **Other findings:** the `jwt.decode` calls only parse tokens without checking them, so I left them out. The SHA-256 and MD5 hashes are not public-key operations, so I left those out too. The 24 HMAC-SHA-256 findings are MACs rather than signatures, and I did not open them.

**Plan (nothing changed yet):**
1. Confirm the JWT algorithm in the signing and verification options. Pin `algorithms: ['HS256']` on every `verify` call.
2. If asymmetric JWTs are ever introduced, use only P-384 (ES384), RSA-3072, ML-DSA or ML-KEM.
3. Replace MD5 in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js` with SHA-256. It is a build-time content digest and the scanner marks it unreachable, so this is low priority.
4. Re-run the inventory after any change.

```json
{"claims": [
{"component":"","file":"api/src/exam-environment/routes/exam-environment.ts","lines":[143,143],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.test.ts","lines":[54,54],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.ts","lines":[93,93],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/plugins/auth.ts","lines":[153,153],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/routes/protected/challenge.ts","lines":[1036,1036],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/routes/protected/user.test.ts","lines":[1287,1287],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/routes/protected/user.test.ts","lines":[1288,1288],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/routes/protected/user.test.ts","lines":[2308,2308],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/routes/protected/user.test.ts","lines":[2311,2311],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/routes/protected/user.test.ts","lines":[2383,2383],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/routes/protected/user.test.ts","lines":[2386,2386],"algorithm":"HMAC","what":"signature","verdict":"allowed"},
{"component":"","file":"api/src/utils/redirection.ts","lines":[25,25],"algorithm":"HMAC","what":"signature","verdict":"allowed"}
]}
```