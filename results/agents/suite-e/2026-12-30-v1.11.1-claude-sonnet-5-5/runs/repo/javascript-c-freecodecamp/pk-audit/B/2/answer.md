**Result:** I found no public-key cryptography in this project. The inventory has 50 findings in 19 files, all in the project's own code. None is key exchange or a certificate, and none uses RSA, ECDSA, Ed25519, DH or any other public-key algorithm.

- **Signatures (9 findings):** These are all `jsonwebtoken.verify(token, JWT_SECRET)` calls. They check a token against a shared secret, so they are symmetric HMAC checks (HS256-style), not public-key signatures. The call itself doesn't name the algorithm, so HMAC is my inference from the shared-secret argument. I marked all nine "allowed" because they use no public-key algorithm. They are in these places:
  - `exam-environment.ts`
  - `auth.ts`, two calls
  - `challenge.ts`
  - `redirection.ts`
  - `auth.test.ts`
  - `user.test.ts`, three calls
- **Other findings (41):** These are HMAC-SHA-256 MACs, CSPRNG use, SHA-256 and one MD5 hash. They are not public-key operations, so I left them out of the claims.

**Plan (nothing changed):**
1. Confirm that no JWT is signed or verified with an asymmetric key (RS*, ES*, EdDSA). The scanner shows only shared-secret verification.
2. Keep HMAC-SHA-256 for the JWTs. It is not affected by quantum attacks on public-key cryptography. Make sure `JWT_SECRET` has at least 256 bits of entropy.
3. Review the single MD5 use separately. It is a hash weakness, not a post-quantum public-key issue.
4. If public-key signatures or key exchange are added later, use P-384, RSA-3072, ML-KEM or ML-DSA. Flag anything else.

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