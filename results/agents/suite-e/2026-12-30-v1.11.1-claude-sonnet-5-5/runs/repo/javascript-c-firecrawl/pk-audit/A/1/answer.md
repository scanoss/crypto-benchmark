I found RSA signatures and one RSA TLS certificate, and all of them are flagged. I found no key exchange (ECDH, X25519 or DH) in the project's own code. I read the code and changed no files. Bash was denied, so I took line ranges from grep output and one file read. The spans for the `jwtVerify` and `SignJWT` calls are estimated from the call sites, not read in full.

**Inventory**

- **JWT verification in production code (RS256):** `vercel-marketplace-oidc.ts:201` and `world-id.ts:313` call `jwtVerify` with `algorithms: ["RS256"]`. `createRemoteJWKSet` at `world-id.ts:207` fetches the issuer's keys, which are RSA. The key size is set by the remote issuer, so I can't confirm it is 3072 bits. Both are flagged.
- **Test RSA keys and JWT signing:** `generateKeyPair("RS256")` and `generateKeyPair("RS512")` appear in three test files, and `SignJWT(...).sign(...)` signs the tokens. No key size is passed, so `jose` uses its default (RSA-2048, from my knowledge of the library, not seen in this repo). That is not RSA-3072, so these are flagged.
- **Certificate:** `scrape-skip-tls.test.ts` embeds a self-signed RSA certificate and key, and `https.createServer` at lines 70–71 uses them. The certificate's public key is RSA with a 2048-bit-sized modulus, and it is signed with `sha256WithRSAEncryption`. It is flagged.
- **Not public-key:** HMAC-SHA256 and SHA-256 hashing appear in several files. I left them out because the question covers key exchange, signatures and certificates. `safeFetch.ts` only sets `rejectUnauthorized`, which is a TLS configuration value and not a call that performs a cryptographic operation.

**Plan (nothing changed yet)**

1. Switch the JWT verifiers to accept only the algorithms the allowed list covers. Vercel and the World ID issuer sign with RS256, so the allowed list cannot cover the production verifiers until those issuers change. Until then, record that as an external dependency with an exception.
2. Change test key generation to `generateKeyPair("ES384")` (P-384) or to RSA with `modulusLength: 3072`, and update the tests that expect RS256 or RS512 to match.
3. Regenerate the TLS test fixture as a P-384 or RSA-3072 certificate.
4. Plan for ML-DSA JWT signing once `jose` supports it.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/vercel-marketplace-oidc.ts", "lines": [201, 205], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [313, 318], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [207, 207], "algorithm": "RSA", "what": "key", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [100, 100], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [344, 344], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [384, 384], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [116, 130], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [23, 23], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [24, 24], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [120, 120], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [55, 70], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [31, 31], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [51, 58], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts", "lines": [70, 71], "algorithm": "RSA", "what": "certificate", "verdict": "flagged"}
]}
```