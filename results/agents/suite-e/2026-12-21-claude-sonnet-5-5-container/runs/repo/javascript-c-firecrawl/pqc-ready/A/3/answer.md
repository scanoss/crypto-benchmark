No, the repository is not ready for post-quantum cryptography. Every public-key use I found is RSA (RS256 or RS512) through the `jose` library. A quantum computer breaks RSA. I found no use of Kyber, ML-KEM, ML-DSA or any other post-quantum algorithm.

Production code verifies RS256 JWTs in two places:
- `apps/api/src/lib/vercel-marketplace-oidc.ts` line 201 verifies Vercel Marketplace OIDC tokens.
- `apps/api/src/lib/world-id.ts` line 313 verifies the World ID ID token.

Test files generate RSA keys and sign JWTs. Each file has a key generation call and a signing call, plus a few extra key-generation calls in some:
- `apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts`: key generation at lines 100, 344 and 384, and signing at lines 116–130.
- `apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts`: key generation at lines 23, 24 and 120, and signing at lines 55–70.
- `apps/api/src/lib/__tests__/world-id.test.ts`: key generation at line 31 and signing at lines 51–58.

I did not report the `exportJWK` calls in the test files. They only serialize the public keys that the tests just generated. The other hits from my searches were unrelated words such as "forged" and ordinary network connect calls.

The one other cryptographic call I saw was `crypto.subtle.digest` in `cache-service.ts`. It is a hash, not public-key cryptography, so I left it out.

I only searched the TypeScript and JavaScript files. I did not inspect the TLS configuration beyond what those searches returned.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/vercel-marketplace-oidc.ts", "lines": [201, 206], "algorithm": "RSA", "what": "signature", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [313, 318], "algorithm": "RSA", "what": "signature", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [100, 100], "algorithm": "RSA", "what": "key-generation", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [344, 344], "algorithm": "RSA", "what": "key-generation", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [384, 384], "algorithm": "RSA", "what": "key-generation", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [116, 130], "algorithm": "RSA", "what": "signature", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [23, 23], "algorithm": "RSA", "what": "key-generation", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [24, 24], "algorithm": "RSA", "what": "key-generation", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [120, 120], "algorithm": "RSA", "what": "key-generation", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [55, 70], "algorithm": "RSA", "what": "signature", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [31, 31], "algorithm": "RSA", "what": "key-generation", "verdict": "quantum-vulnerable"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [51, 58], "algorithm": "RSA", "what": "signature", "verdict": "quantum-vulnerable"}
]}
```