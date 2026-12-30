**Findings.** I found no public-key cryptography in this repository's own JS/TS source. That means no key exchange, no asymmetric signatures, no certificates, and no TLS or SSH setup. Searches for `generateKeyPair`, `createSign`, `createVerify`, `createECDH`, `publicEncrypt`, `subtle`, forge, jose, X509, RS256/ES256 and similar returned nothing. I read the non-test `jwt.sign` and `jwt.verify` call sites for their arguments. I did not open the test files. The first grep was capped at 100 results, so uses past that cap could have been cut off. The second, narrower grep returned no matches.

The signing that does exist is JWT with a shared secret (`JWT_SECRET`). `jsonwebtoken` defaults to HS256, which is HMAC-SHA-256. No algorithm is passed, so this default is an inference rather than something I saw in the code. HMAC is symmetric, so it is not a public-key algorithm. I marked these "allowed" because the flag rule covers public-key algorithms only. The SHA-256 hashing and `timingSafeEqual` are not public-key either.

Inventory (all verdict "allowed"):
- `api/src/plugins/auth.ts:48`: `jwt.sign` of the access token with `JWT_SECRET`.
- `api/src/plugins/auth.ts:93` and `:153`: `jwt.verify`.
- `api/src/exam-environment/routes/exam-environment.ts:143`: `jwt.verify`.
- `api/src/routes/protected/challenge.ts:1036`: `jwt.verify`.
- `api/src/routes/protected/user.ts:762` and `:1011`: `jwt.sign` of the exam authorization token.
- `api/src/utils/drip-campaign.ts:12` and `api/src/utils/index.ts:30`: SHA-256 hashes.

**Plan (nothing changed).**
1. No flagged algorithms means no migration work is needed for the P-384 / RSA-3072 / ML-KEM / ML-DSA policy.
2. If asymmetric JWTs are introduced later, use ML-DSA, or ES384 on P-384, and reject RS256, ES256 and EdDSA.
3. Set the algorithm explicitly in `jwt.sign` and `jwt.verify` (`algorithms: ['HS256']`) so the HMAC choice does not depend on library defaults.

```json
{"claims": [
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [48, 48], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [93, 93], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [153, 153], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/exam-environment/routes/exam-environment.ts", "lines": [143, 143], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/challenge.ts", "lines": [1036, 1036], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.ts", "lines": [762, 765], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.ts", "lines": [1011, 1014], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/drip-campaign.ts", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/index.ts", "lines": [30, 30], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"}
]}
```