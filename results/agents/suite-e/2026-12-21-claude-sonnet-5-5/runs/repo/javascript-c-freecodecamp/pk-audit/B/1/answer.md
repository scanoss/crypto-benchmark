**Findings**

- The project has no key exchange and no certificates. The inventory has no findings for either.
- It has 12 signature findings, and all of them are `jsonwebtoken` `jwt.verify(token, secret)` calls. They pass a shared string secret, so these are symmetric HMAC checks (HS256 by default). I did not open the source files to confirm that no `algorithms` option is set.
- No RSA, ECDSA, Ed25519, DH or other public-key algorithm appears. Nothing is flagged, because the rule only covers public-key algorithms outside P-384, RSA-3072, ML-KEM and ML-DSA. I marked all 12 verifies "allowed".
- Nine of the 12 verifies are in test files or were reported as reachable. The other three are in `api/src/exam-environment/routes/exam-environment.ts` (line 143), `api/src/plugins/auth.ts` (lines 93 and 153) and `api/src/routes/protected/challenge.ts` (line 1036), which the scanner marked unreachable. I still list them.
- I left out the 9 `jwt.decode` calls because they don't verify anything, so they aren't cryptographic operations.
- I didn't look at the 24 HMAC-SHA-256 MAC findings, the MD5 finding or the SHA-256 findings, because the question covers only key exchange, signatures and certificates. MD5 is weak, but it isn't a public-key algorithm.

**Plan** (nothing has been changed)

1. No public-key migration is needed, because no public-key algorithm is in use.
2. Pin `algorithms: ['HS256']` in each `jwt.verify` call. This blocks algorithm confusion if asymmetric keys are added later.
3. If JWTs are later moved to asymmetric signing, use ML-DSA, or P-384 / RSA-3072 as an interim step.
4. Review the MD5 use separately.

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