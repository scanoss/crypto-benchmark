I found no key exchange, no certificates, and no public-key algorithm in this repository, so nothing is flagged. The inventory has 54 findings, all in the project's own code. I read them from the inventory only and did not open the source files.

**Signatures.** There are 12 `jsonwebtoken.verify` calls, in `auth.ts`, `challenge.ts`, `exam-environment.ts`, `redirection.ts` and the tests. Each one checks a token against a shared secret (`JWT_SECRET`, or a literal `'wrong-secret'` in the tests). That is HMAC signing, which is symmetric. It is not RSA, ECDSA or any other public-key scheme, so I marked all 12 "allowed". The inventory doesn't record the JWT algorithm. HS256 is my inference from the shared-secret calls, not something it reported.

**Key exchange and certificates.** The inventory has no findings for either.

**Left out as out of scope or not a use:**
- The 9 `jwt.decode` calls only parse a token without verifying it.
- The 24 HMAC-SHA-256 findings are MAC uses, not signatures, key exchange or certificates.
- The 3 hashes (SHA-256 twice, MD5 once) are not public-key algorithms.
- I did not list the 6 random-number-generator findings.

The MD5 use in `create-challenge-nodes.js` builds a content digest and is unreachable. It is worth replacing with SHA-256 for hygiene, but it is not a public-key issue.

**Plan, with no changes made yet:**
1. No migration is needed for public-key algorithms, because none are in use.
2. Confirm that the JWT signing calls pin HS256 explicitly, and add an `algorithms` option to `verify` if they don't.
3. If tokens ever move to asymmetric signing, use ML-DSA (or ECDSA on P-384 or RSA-3072 in the interim). This would follow your allow-list.
4. Optionally replace the MD5 digest with SHA-256.

```json
{"claims": [
{"component": "", "file": "api/src/exam-environment/routes/exam-environment.ts", "lines": [143, 143], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.test.ts", "lines": [54, 54], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [93, 93], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [153, 153], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/challenge.ts", "lines": [1036, 1036], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.test.ts", "lines": [1287, 1287], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.test.ts", "lines": [1288, 1288], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.test.ts", "lines": [2308, 2308], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.test.ts", "lines": [2311, 2311], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.test.ts", "lines": [2383, 2383], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.test.ts", "lines": [2386, 2386], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/redirection.ts", "lines": [25, 25], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"}
]}
```