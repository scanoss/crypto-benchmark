**Findings.** I found no key exchange, digital signature or certificate use in this project's own JavaScript or TypeScript source. That means no public-key algorithm is in use, and nothing is flagged.

My searches covered the `crypto` APIs for signing, verifying, key generation, ECDH and public-key encryption. They also covered Web Crypto, the TLS and X.509 APIs, `node-forge`, `jose` and `ssh2`. None of these matched.

The cryptography I did see is symmetric or hash-based, so it is outside the public-key scope of the question:
- **JWTs:** `jsonwebtoken` calls `jwt.sign` and `jwt.verify` with a shared `JWT_SECRET`, in `api/src/plugins/auth.ts` and `api/src/routes/protected/user.ts`. No algorithm option is set, so the library default applies, which is HS256 (HMAC). This is a shared-secret MAC, not a public-key signature. I recorded two of the call sites below, as `unknown` and `allowed`, to be conservative. `jwt.verify` in `api/src/plugins/auth.ts` (line 93) and in `api/src/routes/protected/challenge.ts` (line 1036) is the same pattern.
- **SHA-256:** `createHash('sha256')` in `api/src/utils/drip-campaign.ts` (line 12) and `api/src/utils/index.ts` (line 30). SHA-256 is a hash, not a public-key algorithm.
- **Constant-time compare:** `crypto.timingSafeEqual` in `api/src/plugins/service-bearer-auth.ts`. This is not a cryptographic operation in the sense of your scope.

**Plan (nothing changed):**
1. Make no changes now, since there is no public-key usage to migrate.
2. Keep the JWT signing on a shared secret. If it moves to asymmetric keys later, use only P-384 (ES384), RSA-3072 or ML-DSA.
3. Set `algorithms` explicitly in `jwt.verify` calls to prevent algorithm confusion. The default is not pinned today.
4. Treat TLS as terminated outside this code, such as at a proxy or CDN. It should be audited separately for the same allowed algorithms.

```json
{"claims": [{"component": "", "file": "api/src/plugins/auth.ts", "lines": [48, 48], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"}, {"component": "", "file": "api/src/routes/protected/user.ts", "lines": [762, 762], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"}]}
```