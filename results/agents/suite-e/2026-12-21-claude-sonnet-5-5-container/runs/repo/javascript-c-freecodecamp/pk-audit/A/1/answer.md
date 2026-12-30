No public-key cryptography appears in the project's JavaScript or TypeScript source. I found no RSA, ECDSA, Ed25519, ECDH, DH or DSA call. I also found no certificate or key parsing, no TLS or SSH context, and no ML-KEM or ML-DSA. Nothing is flagged.

**Inventory**
- **JWTs (`jsonwebtoken`):** these are signed and verified with a shared secret (`JWT_SECRET`) and no algorithm option, so they use the library's default HMAC (HS256). It is symmetric, not a public-key algorithm, so I marked these calls "allowed". The calls are:
  - `api/src/plugins/auth.ts`: lines 48, 93 and 153
  - `api/src/exam-environment/routes/exam-environment.ts`: line 143
  - `api/src/routes/protected/challenge.ts`: line 1036
  - `api/src/utils/tokens.ts`: line 13
  - `api/src/utils/redirection.ts`: line 25
  - `api/src/routes/protected/user.ts`: two `jwt.sign` calls at lines 762 and 1011. I did not read their full extent, so they are not in the block.
  - Test files: more `jwt.sign` and `jwt.verify` calls, not listed.
- **Hashes:** SHA-256 in `api/src/utils/drip-campaign.ts` (line 12) and `api/src/utils/index.ts` (line 30). `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js` (lines 10–11) uses MD5 for a content digest. I did not claim the hash uses, because the question covers key exchange, signatures and certificates. MD5 is weak, but it is not a public-key issue.
- **Other findings:**
  - `api/src/plugins/mail-providers/nodemailer.ts` line 76 sets `rejectUnauthorized: false`. That is a configuration value, not a crypto call, but it disables TLS certificate verification, which is worth reviewing.
  - The SSH algorithm names in `packages/shared/src/config/constants.ts` are constants, not uses.

**Plan (nothing changed)**
1. Treat the JWTs as symmetric. HS256 is not affected by a quantum attack on public-key cryptography, so keep it.
2. Make sure `JWT_SECRET` is at least 256 bits, and pin `algorithms: ['HS256']` in the `jwt.verify` calls.
3. Replace MD5 in `create-challenge-nodes.js` with SHA-256. This is a hygiene fix only.
4. Review `rejectUnauthorized: false` in the mail provider.
5. If asymmetric signing is added later, use ML-DSA, or P-384 / RSA-3072 as an interim.

```json
{"claims": [
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [48, 48], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [93, 93], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [153, 153], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/exam-environment/routes/exam-environment.ts", "lines": [143, 143], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/challenge.ts", "lines": [1036, 1036], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/tokens.ts", "lines": [13, 13], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/redirection.ts", "lines": [25, 25], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"}
]}
```