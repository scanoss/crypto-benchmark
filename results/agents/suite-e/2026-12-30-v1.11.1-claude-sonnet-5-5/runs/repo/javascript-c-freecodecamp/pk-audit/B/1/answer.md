**Result: no public-key cryptography found, so nothing is flagged.** The scanner reported 50 findings in 19 files, all in the project's own code. I only called the inventory tools. I didn't open the source files, and I haven't changed anything.

- **Key exchange:** none found.
- **Certificates:** none found.
- **Signatures:** 9 findings, all `jwt.verify(token, JWT_SECRET)` calls from `jsonwebtoken`. Each uses a shared secret, so these are symmetric HMAC checks (HS256 by default), not public-key signatures. I inferred the HMAC part from the shared-secret call. I haven't checked the `algorithms` option. I marked them "allowed" because the flag rule covers public-key algorithms only.
- **Other findings:**
  - 31 are HMAC-SHA-256 or HMAC, which are symmetric.
  - 7 are CSPRNG, which is random number generation.
  - 3 are hashes (SHA-256 and one MD5). I didn't list the hash and MAC findings as claims, because the question covers key exchange, signatures and certificates. The MD5 use is worth a look, but it isn't a public-key issue.

**Plan, before any change:**
1. Confirm the JWT algorithm is pinned to HS256 with the `algorithms` option, so tokens can't switch to RSA or ECDSA.
2. Keep HMAC-SHA-256 for now. Its quantum risk is small, because Grover's algorithm only halves the effective key strength. Use a secret of at least 256 bits.
3. Review the single MD5 use separately, as a legacy-hash question.
4. Re-run the inventory after any change to JWT signing. If asymmetric JWTs are ever introduced, allow only ML-DSA, P-384 or RSA-3072.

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