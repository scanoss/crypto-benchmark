I found no key exchange and no certificates in this repository. The inventory has 50 findings, all in the project's own code. The only signature-type findings are 9 `jsonwebtoken` `jwt.verify` calls, and each one checks the token against a shared secret (`JWT_SECRET`, or `secret` in `redirection.ts`). I didn't open the files to confirm which algorithm `jwt.verify` uses. The inventory lists these calls under HMAC, so I took them as HS256-style HMAC.

HMAC is symmetric, so it isn't a public-key algorithm. By your rule these 9 are "allowed" and nothing is flagged: there is no RSA, ECDSA, Ed25519, DH or ECDH use to flag. The other findings are HMAC-SHA-256, SHA-256, MD5 and CSPRNG calls. I didn't claim them because they aren't key exchange, signatures or certificates. The MD5 use isn't public-key, so your rule doesn't flag it.

**Plan (no changes made):**
1. Leave the JWT HMAC verification as it is. It has no quantum-vulnerable public-key component. Check that `JWT_SECRET` is at least 256 bits.
2. Pin the accepted algorithms explicitly in `jwt.verify` (for example `algorithms: ['HS256']`). Then a later switch to RS256 or ES256 would be a deliberate decision, and you could check it against the allowed list (P-384, RSA-3072, ML-KEM, ML-DSA).
3. Review the MD5 use separately for hash strength. It's outside the public-key scope.
4. Re-run the inventory after any change to the auth code.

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