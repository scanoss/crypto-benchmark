I found only RSA uses in this repository, and all of them are flagged. I changed no files. The plan is at the end.

**Inventory** (the scanner's findings, plus a grep for other public-key calls)
- **Key exchange:** none found. A grep for ECDH, DH, X25519 and `publicEncrypt` in the API source found nothing.
- **Signatures:** every signature is RSA PKCS#1 v1.5, through `jose`.
  - Production code verifies RS256 JWTs. This happens in `vercel-marketplace-oidc.ts` and in `world-id.ts`.
  - The tests generate RS256 and RS512 key pairs and sign JWTs with them.
  - The scanner doesn't report the RSA key size for `jose` `generateKeyPair`. `jose` defaults to 2048 bits, but I didn't confirm that here.
- **Certificates:** one self-signed `localhost` certificate with a 2048-bit RSA key. It is embedded in `scrape-skip-tls.test.ts` and used to start a TLS test server with `https.createServer`. I measured the key size directly. A 2048-bit key is not RSA-3072, so it is flagged.
- **Not public-key, so not claimed:** AES-GCM, HMAC-SHA-256, SHA-256 and random-number calls. The `exportJWK` calls only export the same RSA public keys and the claims below don't include them.

**Plan** (nothing changed yet)
1. **Production verifiers.** `vercel-marketplace-oidc.ts` and `world-id.ts` accept only RS256, because the external issuers (Vercel and World ID) sign with RSA. I can't migrate these on our side. I'd track them as an external dependency and ask whether the issuers support ML-DSA or a P-384 algorithm (ES384). Once they do, I'd extend the `algorithms` allow-list.
2. **Tests.** Switch the generated key pairs to ES384 (P-384) and drop RS512, or keep RS256 and RS512 only where a test checks that those algorithms are accepted or rejected.
3. **TLS fixture.** Regenerate the self-signed certificate with a P-384 key.
4. **Check.** Run the affected tests, then re-run the inventory to confirm that only the external-issuer RS256 verification remains flagged.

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