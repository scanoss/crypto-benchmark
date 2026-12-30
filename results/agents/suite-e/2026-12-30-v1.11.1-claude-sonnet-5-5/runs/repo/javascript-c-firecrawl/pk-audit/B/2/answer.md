**Plan (nothing has been changed).** The inventory shows no key exchange anywhere. The public-key uses are RSA signatures through `jose` and one self-signed TLS fixture. Every public-key use is flagged, because none is P-384, RSA-3072, ML-KEM or ML-DSA.

- **RS256 and RS512 signatures:** These are RSASSA-PKCS1-v1_5 with SHA-256 or SHA-512. They appear in the `generateKeyPair`, `SignJWT` and `jwtVerify` calls. I did not see a modulus size in any of them. `jose`'s default is 2048 bits, which is my assumption and not something the tool showed, so I treat them as not RSA-3072.
- **Production code:** `vercel-marketplace-oidc.ts:201` and `world-id.ts:313` verify RS256 tokens issued by external parties. Moving them to ML-DSA or P-384 depends on what Vercel and World ID publish. The plan is to keep accepting RS256 from those issuers for now and add a PQC or ES384 allow-list when they support it.
- **Tests:** The remaining RSA uses are test fixtures: key generation, JWK export and token signing. They should follow the production change. Switch them to ES384 (P-384) now, and to ML-DSA when `jose` supports it.
- **TLS fixture:** `scrape-skip-tls.test.ts:70` uses a self-signed key and certificate whose algorithm the scan doesn't show. Check what it is and regenerate it as P-384 if it isn't.
- **Symmetric and hash uses:** AES-GCM, HMAC and SHA-256 are out of scope for this question.
- **Order of work:** (1) confirm the key sizes and the fixture algorithm. (2) Make the verifier accept a configurable algorithm list. (3) Update the tests. (4) Re-run the inventory.

```json
{"claims": [
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[101,101],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[116,119],"algorithm":"unknown","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[346,346],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[386,386],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[26,26],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[30,30],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[55,59],"algorithm":"unknown","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[121,121],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[126,126],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[33,33],"algorithm":"RSA","what":"key","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[51,51],"algorithm":"unknown","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[52,52],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts","lines":[70,76],"algorithm":"unknown","what":"certificate","verdict":"flagged"}
]}
```