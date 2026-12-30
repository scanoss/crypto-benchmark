**Findings**

- I found no key exchange, certificates or public-key algorithms in this project's own JS/TS code.
- A search for RS256, ES256, `createSign`, `generateKeyPair`, `createECDH`, `createDiffieHellman`, X509 and `https.createServer` returned nothing. The same search found no explicit `algorithms:` option.
- The only signature-like uses are 12 `jsonwebtoken` `jwt.verify` calls. Each passes a shared string secret (`JWT_SECRET`, `'wrong-secret'` or `secret`). With no algorithm configured, that means HMAC (HS256, which is HMAC-SHA-256). It is symmetric, so it is not a public-key algorithm and nothing is flagged.
- The `jwt.decode` calls only parse a token. They don't verify it, so I left them out as non-cryptographic.
- I didn't open the individual files. The HMAC conclusion comes from the scanner's call matches and the grep above.

**Plan (nothing changed)**

1. No public-key algorithm needs replacing today, so no code change is required.
2. Keep the JWT secret at 256 bits or more. HMAC-SHA-256 is generally regarded as acceptable against quantum attack.
3. If JWTs later move to asymmetric signing, use ML-DSA, or ECDSA P-384 or RSA-3072 as an interim. Pin the `algorithms` option in `jwt.verify` at that point.
4. Add a CI check that fails on RS256/ES256/EdDSA and on any `generateKeyPair` or `createECDH` call.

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