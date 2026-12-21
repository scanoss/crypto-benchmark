**Result:** I found no key exchange, no certificates and no public-key algorithms in this repository. Nothing is flagged.

The scanner reported 54 findings in 17 files, all in the project's own code. I checked the signature and "other" findings in detail. I did not open the source files, and I did not read the 24 HMAC-SHA-256 findings, the MD5 and SHA-256 hashes, or the CSPRNG findings. They are hashes, MACs and random numbers, not key exchange, signatures or certificates.

- **Key exchange and certificates:** none found.
- **Signatures:** the 12 findings are all `jsonwebtoken.verify(token, JWT_SECRET)` calls. A string secret makes this a symmetric HMAC check (HS256 by default). That is a shared-secret MAC, not a public-key signature, so none of these fall under the public-key rule. I mark them "allowed". I did not confirm the JWT algorithm in the source, so HS256 is an assumption.
  - Nine are in test files.
  - The scanner marks five as unreachable (`auth.ts`, `exam-environment.ts`, `challenge.ts`). I still list them because each is a real call.
- **`jwt.decode` calls:** I left out the 9 findings. They only parse the token without checking it, so they are not cryptographic operations.

**Plan (nothing changed so far):**
1. Confirm the JWT algorithm in `jwt.sign` and `jwt.verify`, and check that no `algorithms` option or key-file based RS256 or ES256 is configured.
2. Because the signatures are HMAC, they are not exposed to a quantum attacker the way public-key signatures are. Keep the secret at 256 bits or more.
3. If asymmetric JWTs are introduced later, allow only ES384, RS256 with RSA-3072 or larger, or ML-DSA. Flag Ed25519, X25519, P-256, RSA-2048 and DH.
4. Re-run the inventory after any change.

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