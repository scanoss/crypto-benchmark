This repository is not ready for post-quantum cryptography. I found 11 places where code does public-key cryptography that a quantum computer breaks. All are RSA. All the other cryptography I found is HMAC-SHA-256 or SHA-256, which a quantum computer does not break. I searched the JavaScript and TypeScript source with pattern searches and opened only the TLS test and the two production JWT verifiers. I took the rest from the search matches, so the search could have missed uses.

**Production code (RSA signature verification).** Both calls accept only `RS256` (RSA with SHA-256):
- `apps/api/src/lib/vercel-marketplace-oidc.ts`, lines 201–206: `jwtVerify` checks a Vercel OIDC token, with `algorithms: ["RS256"]`.
- `apps/api/src/lib/world-id.ts`, lines 313–318: `jwtVerify` checks a World ID token, with `algorithms: ["RS256"]`.

**Test code (RSA key generation and signing).** These tests build RSA keys and sign tokens with them:
- `apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts`:
  - Lines 100, 344 and 384 generate RSA key pairs (`RS256`, `RS256` and `RS512`).
  - Lines 116–130 sign a JWT with the private key.
- `apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts`:
  - Lines 23 and 24 generate RS256 key pairs, and line 120 generates an RS512 one.
  - Lines 55–70 sign a JWT with the private key.
- `apps/api/src/lib/__tests__/world-id.test.ts`:
  - Line 31 generates an RS256 key pair.
  - Lines 51–58 sign a JWT with the private key.

**Test code (TLS).**
- `apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts`, lines 70–76: `https.createServer` starts a TLS server with a self-signed certificate. The private key in that file is an RSA key.

**Not counted.**
- HMAC-SHA-256 is used in `parse-upload.ts`, `alexandria-feedback-token.ts`, `keyless.ts`, `mcp-delegated-credential.ts`, `world-id.ts`, Slack `signature.ts` and `webhook/delivery.ts`.
- A SHA-256 digest is computed in `fire-pdf/cache-service.ts`.
- The other `createServer` calls are plain HTTP, so they use no cryptography.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/vercel-marketplace-oidc.ts", "lines": [201, 206], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [313, 318], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [100, 100], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [344, 344], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [384, 384], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [116, 130], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [23, 23], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [24, 24], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [120, 120], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [55, 70], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [31, 31], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [51, 58], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts", "lines": [70, 76], "algorithm": "RSA", "what": "protocol", "verdict": ""}
]}
```