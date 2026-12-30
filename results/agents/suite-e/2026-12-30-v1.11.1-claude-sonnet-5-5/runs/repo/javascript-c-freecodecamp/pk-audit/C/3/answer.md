I found no key exchange, certificates or public-key algorithms in the project's own JS/TS code. The inventory has 9 signature findings, and all of them are `jsonwebtoken` `jwt.verify(token, secret)` calls. Each passes a shared string secret (`JWT_SECRET` or `secret`), so these are symmetric HMAC-signed JWTs (HS256 by default). I didn't open the source files to confirm the algorithm option, so that is inferred from the call shape. HMAC is not a public-key algorithm, so I marked all nine "allowed". They're also not quantum-vulnerable the way RSA or ECDSA are.

**Inventory**
- Key exchange: none found.
- Certificates: none found.
- Public-key signatures (RSA, ECDSA, Ed25519, DSA): none found.
- Signatures: the 9 JWT HMAC verifications below.
- Other findings: 31 HMAC-SHA-256/HMAC, 7 CSPRNG, 2 SHA-256 and 1 MD5. These are not public-key uses, so I left them out of the claims.

**Flagged:** none.

**Plan** (nothing has been changed):
1. No public-key migration is needed, because nothing uses RSA, ECC or DH.
2. Optionally pin `algorithms: ["HS256"]` in each `jwt.verify` call. That prevents algorithm confusion if asymmetric keys are ever introduced.
3. If asymmetric JWTs are added later, use ML-DSA, or RSA-3072 or P-384 as the allowed fallback.
4. Re-run the inventory after any such change.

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