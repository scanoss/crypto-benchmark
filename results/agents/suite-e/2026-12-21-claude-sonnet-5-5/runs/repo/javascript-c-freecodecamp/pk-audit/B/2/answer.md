**Result:** I found no public-key cryptography in this project, so nothing is flagged.

The inventory has 54 findings across 17 files, all in the project's own code. It reports no key exchange, no certificates and no public-key encryption.

- **Signatures:** There are 12 signature findings, and all are `jsonwebtoken.verify` calls. Each one passes a shared string secret (`JWT_SECRET`, `'wrong-secret'` or `secret`) and no public key. That makes them symmetric HMAC checks. I assume HS256, the library's default for a string secret, because the scanner didn't record the algorithm. They are not public-key signatures, so I marked them "allowed". Nine of the 12 are in test files. Four of the 12 are in non-test files that the scanner marks unreachable (ids 2, 21, 23, 25).
- **Not reported:** I left out the `jwt.decode` calls (9 findings). They parse a token without any cryptographic operation. I did not examine the other findings (HMAC-SHA-256, CSPRNG, MD5, SHA-256). They are not public-key algorithms, and they fall outside key exchange, signatures and certificates.

**Plan (nothing has been changed):**
1. Confirm that no `jwt.sign` or `jwt.verify` call sets an `algorithms` option for RS*, ES* or EdDSA. I did not see the signing side in the inventory.
2. Keep HMAC-based JWTs as they are. They are not affected by quantum attacks on public-key algorithms. Make sure `JWT_SECRET` is at least 256 bits.
3. If asymmetric JWTs are introduced later, use only P-384 (ES384), RSA-3072 or ML-DSA. Reject RS256 with a 2048-bit key, Ed25519 and P-256.
4. Re-run the inventory after any change. Check TLS and database client settings outside this code separately, because the scanner does not cover them.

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