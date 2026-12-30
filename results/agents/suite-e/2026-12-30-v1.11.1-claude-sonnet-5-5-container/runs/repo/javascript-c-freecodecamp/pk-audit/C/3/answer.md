**Findings:** I found no key exchange, no certificates and no public-key signatures in this project's own JS/TS code. So nothing is flagged. The inventory covers 50 findings in 19 files, all project code and all reachable. I did not read the source files myself. This answer rests on the scanner's inventory only.

- **Key exchange and certificates:** none found.
- **Signatures:** the nine findings the scanner labels "signature" are all `jwt.verify(token, JWT_SECRET)` calls from `jsonwebtoken`. They use a shared secret, so they are HMAC (HS256) checks, not RSA, ECDSA or EdDSA. The scanner left the algorithm field empty for these. I took HMAC-SHA-256 from the secret-based call, and I did not read the code to confirm that no `algorithms` option is set. HMAC is symmetric and isn't a public-key algorithm, so I marked these "allowed". This covers `auth.ts`, `exam-environment.ts`, `challenge.ts`, `redirection.ts`, and the tests in `auth.test.ts` and `user.test.ts`.
- **Other crypto, not public-key:**
  - `jwt.sign` and `@fastify/cookie` sign/unsign use HMAC-SHA-256. These are 28 findings, mostly in tests.
  - SHA-256 hashing appears in `drip-campaign.ts` and `utils/index.ts`.
  - MD5 is used in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js` as a content digest. It is weak, but it isn't a public-key algorithm, so it is outside your flag rule. I'd still replace it with SHA-256 when convenient.
  - Random generation (`randomUUID`, `randomBytes`, `getRandomValues`) is used in 7 places.

I list only the nine signature-labelled verify calls as claims below, because you asked about key exchange, signatures and certificates. The HMAC signing, hashing and random-number calls are summarised above but not listed as claims.

**Plan (nothing changed yet):**
1. Nothing needs migrating for a post-quantum move today, since the project uses no public-key cryptography. HMAC-SHA-256 and SHA-256 stay as they are.
2. Optionally replace the MD5 digest with SHA-256. This is hygiene, not post-quantum work.
3. Add a lint or CI check that fails if RSA, ECDSA, Ed25519, X25519, DH or DSA calls appear outside P-384, RSA-3072, ML-KEM or ML-DSA.
4. If JWTs ever move to asymmetric signing (for example RS256 or ES256), use ML-DSA, or at least P-384 or RSA-3072, from the start.
5. Re-run the inventory after any dependency or TLS changes. It reports no dependency findings, and I did not check transitive dependencies or infrastructure such as TLS termination.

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