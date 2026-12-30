**Findings.** I found no public-key cryptography in this repository's own JS/TS source. That means no key exchange, no asymmetric signatures, no certificates, and no TLS or SSH contexts. Nothing is flagged under your rule (P-384, RSA-3072, ML-KEM or ML-DSA only). Everything below is symmetric or hashing, so I marked it "allowed".

- **JWT:** `jwt.sign` and `jwt.verify` use a shared `JWT_SECRET` with the default algorithm, which is HMAC (HS256). The library's default is an assumption, since no call sets an algorithm. These calls are in `api/src/plugins/auth.ts`, `routes/exam-environment.ts`, `routes/protected/user.ts`, `challenge.ts`, `utils/tokens.ts` and `utils/redirection.ts`.
- **Cookie signing:** `fastifyCookie.sign` and `unsign` use a shared secret. The library is `@fastify/cookie` and its algorithm is not set in this code. I did not claim these calls because I did not verify the algorithm.
- **Hashes:**
  - SHA-256 in `api/src/utils/index.ts` and `api/src/utils/drip-campaign.ts`.
  - MD5 in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js`. It is only a content digest for cache purposes, but it is a weak hash.
- **Not claimed:** `crypto.timingSafeEqual` and `randomUUID` aren't claimed, since they aren't key, hash or MAC operations. Test-file `jwt.sign` calls are repeats of the same HMAC pattern, so I left them out of the claims.

**Plan (no files changed):**
1. No public-key migration is needed, because there are no public-key uses to replace.
2. Optionally, set the JWT algorithm explicitly (for example `algorithms: ['HS256']` on `jwt.verify`), so a library default can't change it.
3. Optionally, replace MD5 with SHA-256 in `create-challenge-nodes.js`. This is hygiene only.
4. If asymmetric JWTs or TLS client code are added later, use P-384, RSA-3072, ML-KEM or ML-DSA.

```json
{"claims": [
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [48, 48], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [93, 93], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/plugins/auth.ts", "lines": [153, 153], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/exam-environment/routes/exam-environment.ts", "lines": [143, 143], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/challenge.ts", "lines": [1036, 1036], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.ts", "lines": [762, 765], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/routes/protected/user.ts", "lines": [1011, 1014], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/tokens.ts", "lines": [13, 13], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/redirection.ts", "lines": [25, 25], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/drip-campaign.ts", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "api/src/utils/index.ts", "lines": [30, 30], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js", "lines": [10, 13], "algorithm": "MD5", "what": "hash", "verdict": "allowed"}
]}
```