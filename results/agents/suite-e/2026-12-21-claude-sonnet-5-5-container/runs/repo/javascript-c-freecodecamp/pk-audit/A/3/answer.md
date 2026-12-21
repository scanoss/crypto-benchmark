**Findings:** I found no public-key cryptography in this repository's own JS/TS source. That means no key exchange, no asymmetric signatures, no certificate parsing, no key generation and no TLS or SSH contexts. So nothing is flagged as a public-key algorithm outside P-384, RSA-3072, ML-KEM and ML-DSA.

What the code does use:
- **JWTs:** `jsonwebtoken` sign and verify calls use a shared secret, `JWT_SECRET`. That is the default HMAC (HS256), a symmetric MAC and not a public-key signature. I marked these "allowed".
- **Hashes:** SHA-256 is used in `drip-campaign.ts` and `utils/index.ts`. MD5 is used in the Gatsby plugin as a content digest. These aren't public-key algorithms, so I marked them "allowed". MD5 is weak, so you may still want to replace it.
- **Other mentions, not uses:** `nodemailer.ts` sets `tls: { rejectUnauthorized: false }`. That is a configuration value and not a call, so I didn't report it. It does turn off certificate validation for mail, so it deserves a separate review. The `'ssh-rsa'` string in `constants.ts` is only a constant.
- **Tests:** I left out the test-file `jwt.sign` and `jwt.verify` calls. They use the same HS256 pattern.

I didn't report `crypto.timingSafeEqual` in `service-bearer-auth.ts` or `crypto.randomUUID`. They are neither a hash nor a MAC nor a key operation.

**Plan (nothing has been changed):**
1. Keep HS256 JWTs as they are. Optionally pass an explicit `algorithms: ['HS256']` to `jwt.verify` to pin the algorithm.
2. Replace the MD5 digest in `create-challenge-nodes.js` with SHA-256 if you want to remove weak hashes.
3. Review `rejectUnauthorized: false` in the mail provider, and tighten it if it applies outside development.
4. If asymmetric JWTs or certificates are added later, use P-384, RSA-3072, ML-KEM or ML-DSA.

```json
{"claims": [
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [48, 48], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [93, 93], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [153, 153], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/exam-environment/routes/exam-environment.ts", "lines": [143, 143], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/challenge.ts", "lines": [1036, 1036], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.ts", "lines": [762, 765], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.ts", "lines": [1011, 1014], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/redirection.ts", "lines": [25, 25], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/tokens.ts", "lines": [13, 13], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/drip-campaign.ts", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/index.ts", "lines": [30, 30], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 12], "algorithm": "MD5", "what": "hash", "verdict": "allowed"}
]}
```