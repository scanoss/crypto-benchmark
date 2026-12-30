**Short answer: no.** The inventory shows RSA signatures only, and no post-quantum algorithms. Every quantum-vulnerable use is RSA with RS256 or RS512, handled through the `jose` library. I found no key exchange, ECDH, ECDSA or public-key encryption.

**Production code.** There are two uses, both JWT verification pinned to RS256:
- `apps/api/src/lib/vercel-marketplace-oidc.ts`, lines 201-206. It verifies the Vercel OIDC token.
- `apps/api/src/lib/world-id.ts`, lines 313-318. It verifies the World ID ID token.

Both verify tokens issued by third parties. Moving off RSA depends on those issuers offering post-quantum signatures, so you can't fix it on your side alone.

**Test code.** The other uses are RSA key generation and signing in tests:
- `auth-vercel-oidc.test.ts`: lines 100, 344, 384 and 386.
- `vercel-marketplace-oidc.test.ts`: lines 23, 24, 120 and 126.
- `world-id.test.ts`: lines 31 and 51-52.

**Not counted:**
- `scrape-skip-tls.test.ts` (lines 70-76) opens an HTTPS server with a self-signed certificate. The inventory doesn't say which key type that certificate uses, so I didn't list it.
- The `SignJWT` calls don't fix an algorithm on their own line. The RS256 header is set separately, and I counted that line.
- The inventory also lists SHA-256, HMAC-SHA-256 and AES-256-GCM. These are symmetric or hash primitives, so I left them out.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/vercel-marketplace-oidc.ts", "lines": [201, 206], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [313, 318], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [100, 100], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [344, 344], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [384, 384], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [386, 386], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [23, 23], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [24, 24], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [120, 120], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [126, 126], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [31, 31], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [51, 52], "algorithm": "RSA", "what": "signature", "verdict": ""}
]}
```