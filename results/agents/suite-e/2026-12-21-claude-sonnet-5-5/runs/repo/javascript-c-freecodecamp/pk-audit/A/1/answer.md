I found no public-key cryptography in this repository, so nothing is flagged. I searched the JS and TS source with Grep only. I did not open or read any files in full.

**Inventory**
- **Key exchange:** none. I found no ECDH, DH, X25519 or TLS context creation.
- **Certificates:** none. The "certificate" hits are freeCodeCamp course certificates (routes and curriculum names), not X.509 or crypto certificates.
- **Signatures:** the only signing is JWT through `jsonwebtoken`. It uses a shared secret (`JWT_SECRET`) with no algorithm option, so it defaults to HS256, which is HMAC-SHA256. It is symmetric, so it is not a public-key algorithm and I marked it "allowed".
  - `api/src/plugins/auth.ts:48` calls `jwt.sign`.
  - `api/src/plugins/auth.ts:93` and `:153` call `jwt.verify`.
  - `api/src/exam-environment/routes/exam-environment.ts:143` calls `jwt.verify`.
  - `api/src/routes/protected/challenge.ts:1036` calls `jwt.verify`.
- **Other crypto:** it is only SHA-256 hashing (`api/src/utils/drip-campaign.ts:12` and `api/src/utils/index.ts:30`), random bytes and UUIDs, and a constant-time compare. None of that is public-key, so I left it out of the claims.
- **Tests:** the test files also call `jwt.sign` and `jwt.verify` with the same shared secret. I left them out of the claims.

**Plan (nothing changed)**
1. No public-key algorithm needs migrating, so no code change is required now.
2. Keep an eye on the JWT code. If it ever moves to RS256, ES256 or EdDSA, those algorithms would be flagged, and the replacement should be ML-DSA, P-384 or RSA-3072.
3. If you want a PQ-hardening step, set the JWT algorithm explicitly (`algorithms: ['HS256']` on verify) and make sure the secret is at least 256 bits.
4. TLS is probably terminated outside this repository, in infrastructure. I saw no TLS setup in the code, so audit that layer separately.

```json
{"claims": [
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [48, 48], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [93, 93], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [153, 153], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/exam-environment/routes/exam-environment.ts", "lines": [143, 143], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/challenge.ts", "lines": [1036, 1036], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"}
]}
```