**Findings.** I found no public-key cryptography in this repository. That means no key exchange, no certificates, and no asymmetric signatures such as RSA, ECDSA, Ed25519, DH or ECDH. A search of the JS/TS source for key-pair generation, signing, ECDH, DH, public-key encryption, X.509, `privateKey`, RS256/ES256 and WebCrypto `subtle` calls returned nothing.

The only "signature" uses are 12 `jsonwebtoken` `jwt.verify(token, secret)` calls. They pass a shared string secret, so they are symmetric HMAC (HS256 by default). That is not public-key cryptography, so I marked them "allowed". The scanner also lists HMAC-SHA-256, SHA-256, MD5 and CSPRNG findings. I didn't cover those in the claims, because the question asks about key exchange, signatures and certificates.

Some of these calls are in test files, and the scanner marks 4 of the 12 as unreachable. I included all 12.

**Plan (nothing changed yet):**
1. Treat the JWT HMAC use as out of scope for the post-quantum migration. Symmetric HMAC-SHA-256 with a strong secret is not broken by Shor's algorithm.
2. Confirm the JWT algorithm is pinned (`algorithms: ['HS256']`) on every `verify` and `sign` call. This stops a later switch to RS256 or ES256 from slipping in unnoticed.
3. Add a CI check that fails if RSA, EC, DH or X25519 usage appears. Anything new must be P-384, RSA-3072, ML-KEM or ML-DSA.
4. Check the MD5 finding separately. It is a hash and not a public-key algorithm, but it should not be used for security purposes.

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