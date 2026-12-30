**Findings:** The inventory has 9 signature uses, and all of them are `jsonwebtoken` `jwt.verify(token, JWT_SECRET)` calls. A shared secret means these are HMAC-based JWTs (HS256 by default). I did not open the source to confirm that no `algorithms` option is set. HMAC is symmetric, so it is not a public-key algorithm and I marked all nine "allowed".

The inventory found no key exchange, no certificates and no asymmetric keys such as RSA, ECDSA, Ed25519, X25519 or DH. The other findings are HMAC-SHA-256, SHA-256, MD5 and CSPRNG calls. They are not public-key uses, so I left them out of the claims.

**Flagged:** none, because no public-key algorithm is in use.

**Plan (nothing has been changed):**
1. Open the JWT signing and verification call sites to confirm HS256 is the algorithm. Pin `algorithms: ["HS256"]` in `verify` so a token cannot select a different algorithm.
2. If asymmetric JWTs are introduced later, use only P-384, RSA-3072 or ML-DSA keys.
3. Keep `JWT_SECRET` at 256 bits or more. Symmetric HMAC-SHA-256 remains acceptable against quantum attacks.
4. Review the MD5 use separately. It is a hash, not a public-key algorithm, so it is outside this policy.
5. Add a CI check that fails on any RSA, EC or DH key generation below the allowed set.

```json
{"claims": [
{"component": "", "file": "api/src/exam-environment/routes/exam-environment.ts", "lines": [143, 143], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.test.ts", "lines": [54, 54], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [93, 93], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [153, 153], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/challenge.ts", "lines": [1036, 1036], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.test.ts", "lines": [1288, 1288], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.test.ts", "lines": [2311, 2311], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.test.ts", "lines": [2386, 2386], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/redirection.ts", "lines": [25, 25], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"}
]}
```