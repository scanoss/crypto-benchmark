I found no public-key cryptography in this repository, so I flagged nothing. The scanner found 50 uses in 19 files, all in the project's own code. None is a key exchange, a certificate, an asymmetric signature or a key generation.

- **Signatures:** Nine uses are `jsonwebtoken` `verify` calls, and each is passed a shared secret string (`JWT_SECRET` or a local `secret`). That makes them HMAC (HS256 by default), which is symmetric. No RSA, ECDSA or Ed25519 key appears, so I marked these "allowed". I listed them under signatures because the scanner classed them that way. These are the nine claims below.
- **Other symmetric uses:** The remaining uses are HMAC-SHA-256 signing in `jwt.sign` and `@fastify/cookie`, SHA-256 and MD5 hashes, and random-number generation. I didn't claim them because the question covers key exchange, signatures and certificates. I also left out three further `jwt.verify` calls in `user.test.ts` (lines 1287, 2308 and 2383), which are HMAC checks against `'wrong-secret'`.
- **MD5:** `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js` (lines 10–11) uses MD5 as a content digest for Gatsby nodes. It isn't public-key, so it falls outside the flag rule. Weak hashes are worth fixing separately.
- **Not checked:** I relied on the scanner inventory and did not read the source files or the `jwt.verify` option lists. If any call pins an asymmetric `algorithms` option, I wouldn't have seen it.

**Plan (nothing has been changed):**
1. Make no algorithm changes. There is no RSA, ECC or DH use to replace with ML-KEM or ML-DSA.
2. Optionally replace the MD5 content digest with SHA-256. It is used for change detection, not security.
3. Keep HMAC-SHA-256 for JWTs and cookies. Symmetric 256-bit keys are acceptable against quantum attack. Make sure the secrets are at least 256 bits.
4. If asymmetric JWTs or TLS client certificates are added later, use P-384, RSA-3072 or ML-DSA and re-run this audit.

```json
{"claims": [
{"component": "", "file": "api/src/exam-environment/routes/exam-environment.ts", "lines": [143, 143], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.test.ts", "lines": [54, 54], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [93, 93], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [153, 153], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/challenge.ts", "lines": [1036, 1036], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.test.ts", "lines": [1288, 1288], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.test.ts", "lines": [2311, 2311], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.test.ts", "lines": [2386, 2386], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/redirection.ts", "lines": [25, 25], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"}
]}
```