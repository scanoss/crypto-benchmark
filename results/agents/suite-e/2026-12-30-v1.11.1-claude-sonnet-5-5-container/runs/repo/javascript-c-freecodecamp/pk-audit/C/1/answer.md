**Findings**

The project has no public-key cryptography. I found no key exchange (ECDH, DH, X25519), no certificates and no asymmetric signatures (RSA, ECDSA, Ed25519). I found no TLS or key-generation calls either.

Every "signature" in the inventory is a `jsonwebtoken` call that uses a shared secret (`JWT_SECRET`). That is an HMAC (HS256), which is symmetric and not a public-key algorithm. So nothing is flagged. I marked these as "allowed" because the flag rule covers public-key algorithms only.

The JWT uses I reported are the inventory's nine `jwt.verify` calls and the three `jwt.sign` calls in non-test code. I didn't claim the `jwt.sign` calls in test files. I did not check which algorithm jsonwebtoken actually uses. HS256 is its default when you pass a secret, and I saw no algorithm option. That is an assumption, not something I confirmed.

**Plan (nothing changed yet)**
1. Nothing needs replacing for the P-384, RSA-3072, ML-KEM or ML-DSA rule, because the project uses no public-key algorithms.
2. Check that `jwt.sign` and `jwt.verify` pin `algorithms: ['HS256']`. Pinning blocks algorithm confusion. If tokens ever move to asymmetric keys, use ML-DSA.
3. Keep `JWT_SECRET` and `COOKIE_SECRET` long, at least 256 bits. HMAC-SHA-256 stays acceptable against quantum attacks.
4. I saw SHA-256 hashing in `utils/index.ts:30` and `utils/drip-campaign.ts:12`, so no change is needed there. The inventory also reports one MD5 use that I did not locate or review. Confirm it isn't used for security.

```json
{"claims": [
{"component": "", "file": "api/src/exam-environment/routes/exam-environment.ts", "lines": [143, 143], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.test.ts", "lines": [54, 54], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [93, 93], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [153, 153], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [48, 48], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/challenge.ts", "lines": [1036, 1036], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.test.ts", "lines": [1288, 1288], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.test.ts", "lines": [2311, 2311], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.test.ts", "lines": [2386, 2386], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/redirection.ts", "lines": [25, 25], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.ts", "lines": [762, 765], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.ts", "lines": [1011, 1014], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/tokens.ts", "lines": [13, 13], "algorithm": "HMAC", "what": "signature", "verdict": "allowed"}
]}
```