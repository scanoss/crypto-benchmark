**Result:** I found no key exchange, no certificates and no public-key algorithms (RSA, ECDSA, Ed25519, DH or similar) in the project's JavaScript and TypeScript. The scanner reported 50 findings, all in the project's own code and all reachable. Nothing is flagged.

**Signatures:** Nine findings are `jsonwebtoken` `jwt.verify(token, JWT_SECRET)` calls. They pass a shared secret string, which makes them HMAC-based (HS256-style) token checks. They are not asymmetric signatures, so I marked them "allowed". The scanner did not name an algorithm for these nine, and I didn't open the source to confirm the HS256 default. The calls are:
- `api/src/exam-environment/routes/exam-environment.ts:143`
- `api/src/plugins/auth.ts:93` and `:153`
- `api/src/routes/protected/challenge.ts:1036`
- `api/src/utils/redirection.ts:25`
- `api/src/plugins/auth.test.ts:54`
- `api/src/routes/protected/user.test.ts:1288`, `:2311` and `:2386`

**Other cryptography (not in scope, left out of the claims):**
- **HMAC-SHA-256:** JWT signing and cookie signing, in `auth.ts`, `user.ts`, `tokens.ts`, `cookies.ts` and the tests.
- **SHA-256:** `drip-campaign.ts` and `utils/index.ts`.
- **Random generation:** `randomUUID`, `randomBytes` and `getRandomValues`.
- **MD5:** used for a content digest in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js:10-11`. It's a weak hash, but not a public-key algorithm, so it falls outside your flag rule.

**Plan (nothing changed):**
1. No algorithm needs replacing for the post-quantum migration, because the project has no public-key use to migrate.
2. Keep HMAC-SHA-256 and SHA-256. Symmetric and hash primitives are not broken by quantum attacks at these sizes, provided the secrets are long enough (at least 256 bits).
3. Optionally replace the MD5 content digest with SHA-256 to remove a weak hash.
4. Pin the `algorithms: ['HS256']` option in `jwt.verify` calls. Doing so keeps a future switch to asymmetric JWTs from silently adding RSA or ECDSA.
5. Re-scan after any dependency or TLS change. TLS is probably terminated outside this code, so the scanner can't see it.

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