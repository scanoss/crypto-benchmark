The project has no key exchange, and none of its public-key uses is P-384, RSA-3072, ML-KEM or ML-DSA. Every public-key use is RSA, so all of them are flagged. I read the scanner inventory for the project and opened one file to check the test TLS key. I did not change anything.

**Key exchange.** The inventory has no findings.

**Signatures.** These are all RSA PKCS#1 v1.5 through `jose`, with RS256 and RS512 as the algorithms:
- **Production code:** `apps/api/src/lib/vercel-marketplace-oidc.ts:201-206` and `apps/api/src/lib/world-id.ts:313-318` verify JWTs with RS256.
- **Test code:** the tests in `auth-vercel-oidc.test.ts`, `vercel-marketplace-oidc.test.ts` and `world-id.test.ts` generate RS256 and RS512 key pairs and sign JWTs with them. The scanner doesn't report an algorithm for the three bare `SignJWT` calls. I listed them as RSA because the tests sign with RS256 or RS512 keys, but I didn't confirm that in the source.
- **Key material:** the scanner also lists `exportJWK` calls on those public keys. I left them out as separate claims, since each is the same key as the `generateKeyPair` call next to it.

**Certificates and TLS.** `apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts:70-76` starts an HTTPS server with a self-signed key and certificate. The scanner doesn't state the key type. The PEM private key at lines 11-39 is about the size of an RSA-2048 key, so I recorded it as RSA. That is an inference from size, not something I parsed.

**Not flagged.** AES-GCM, HMAC-SHA-256, SHA-256 and random-number findings are symmetric or hash uses, so they aren't public-key algorithms. I left them out.

**Plan (nothing changed yet)**
1. **Production first.** The two RS256 verifications are the only production public-key uses.
   - Both verify tokens from external issuers (the Vercel Marketplace and World ID), so the issuers decide the algorithm. Check what they support, and whether they will support ML-DSA JWTs.
   - Until then, keep RS256 and record it as an accepted risk with an owner. Moving to RSA-3072 or P-384 only helps if the issuer signs with them.
2. **Tests.** Parameterize the key-pair helpers so the algorithm is set in one place. Switch the test keys to the production-supported algorithm once step 1 settles it. Keep the RS512 tests only if the code still needs to reject that algorithm.
3. **TLS fixture.** Regenerate the self-signed certificate with P-384 or RSA-3072.
4. **Guard.** Add a CI check that fails on new `generateKeyPair`, `SignJWT` or `jwtVerify` uses with algorithms outside the allowed list.

```json
{"claims": [
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[116,119],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[386,386],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[55,59],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[126,126],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[51,52],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts","lines":[70,76],"algorithm":"RSA","what":"certificate","verdict":"flagged"}
]}
```