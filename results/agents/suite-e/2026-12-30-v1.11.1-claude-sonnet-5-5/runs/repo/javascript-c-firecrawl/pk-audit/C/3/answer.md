The scan found no key exchange in the project. It found RSA signatures (all flagged) and one TLS test fixture. Nothing has been changed.

**Inventory**
- **Key exchange:** none (no ECDH, DH, X25519 or similar).
- **Signatures:** every one is RSA PKCS#1 v1.5 through `jose`, using RS256 or RS512.
  - **Production code:**
    - `apps/api/src/lib/vercel-marketplace-oidc.ts:201-206` verifies a Vercel OIDC token with `jwtVerify`, restricted to RS256.
    - `apps/api/src/lib/world-id.ts:313-318` verifies a World ID token with `jwtVerify`, restricted to RS256.
  - **Tests:** the other signing and key-generation calls are in `auth-vercel-oidc.test.ts`, `vercel-marketplace-oidc.test.ts` and `world-id.test.ts`.
  - **RSA key size:** the scan does not show the modulus size. `jose` defaults to 2048 bits for `generateKeyPair`. The production verifiers use keys fetched from the issuer, so their size is not visible here. Either way RSA is vulnerable to a quantum attacker, so I flagged all of it, including any 3072-bit keys.
- **Certificates and TLS:** `apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts:70-76` starts an `https.createServer` with an embedded self-signed key and certificate. The files only show a PEM `PRIVATE KEY` and `CERTIFICATE` block, so the algorithm is unknown and I flagged it.
- **Non-public-key crypto (not claimed):** AES-256-GCM, HMAC-SHA-256 and SHA-256 hashing are present. They are outside the public-key rule.

**Plan (nothing changed yet)**
1. Confirm the key size and algorithm of the TLS fixture and of the issuer JWKS keys (Vercel and World ID).
2. Production verifiers (`vercel-marketplace-oidc.ts`, `world-id.ts`): these accept whatever the external issuers sign with. Migration depends on the issuers offering ML-DSA or at least ES384 (P-384). Meanwhile, keep the `algorithms` allow-list explicit and add a P-384 option once the issuers support it.
3. Tests: switch fixtures to ES384, or to RS384 with a 3072-bit key (`modulusLength: 3072`), in step with the verifier changes. Drop the RS512 cases or keep them only as negative tests.
4. TLS fixture: regenerate the self-signed certificate with a P-384 key.
5. Re-run the inventory and check that no flagged items remain.

```json
{"claims": [
{"component": "", "file": "apps/api/src/lib/vercel-marketplace-oidc.ts", "lines": [201, 206], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/world-id.ts", "lines": [313, 318], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [100, 100], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [116, 119], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [344, 344], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [384, 384], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts", "lines": [386, 386], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [23, 23], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [24, 24], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [55, 59], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [120, 120], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts", "lines": [126, 126], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [31, 31], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/lib/__tests__/world-id.test.ts", "lines": [51, 52], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts", "lines": [70, 76], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```