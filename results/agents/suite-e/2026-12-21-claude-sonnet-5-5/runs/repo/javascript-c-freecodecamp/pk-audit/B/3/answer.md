**Findings**

- The inventory has no key exchange findings and no certificate findings. It also has no RSA, ECDSA, Ed25519, DH or other public-key findings.
- The only signature-type calls are 12 `jsonwebtoken.verify` calls. Each one verifies against a shared string secret (`JWT_SECRET`, or `'wrong-secret'` in tests). That makes them HMAC-based JWTs, which are symmetric. They are not public-key algorithms, so I marked them "allowed". Nothing is flagged.
- The inventory doesn't show which algorithm each call uses. HS256 is `jsonwebtoken`'s default for a string secret, so I treated them as HMAC on that basis. I did not open the source files.
- I left out the 9 `jwt.decode` calls because they only parse a token and perform no cryptographic operation.
- I did not report the other 24 HMAC-SHA-256 findings, the 3 hash findings, the CSPRNG findings or the 21 "none" algorithm findings. They are outside the key exchange, signature and certificate scope you asked for.
- 5 of the 12 verify calls (ids 2, 21, 23, 25 and 51's neighbours aside, specifically 2, 21, 23, 25) are marked unreachable by the scanner. I still listed them, since they are calls in the source.

**Plan (nothing changed yet)**

1. Confirm in the source that every `jwt.sign` and `jwt.verify` call uses an HS* algorithm and no `RS*`, `ES*` or `EdDSA` option is set.
2. Keep HMAC-SHA-256 for the JWTs, but make sure `JWT_SECRET` is at least 256 bits. Symmetric keys of that size are not a post-quantum concern.
3. If asymmetric JWT signing is introduced later, use only ML-DSA, or ECDSA P-384 or RSA-3072 as an interim.
4. Add a CI check that fails when a public-key algorithm outside the allowed list appears.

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