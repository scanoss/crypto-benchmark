I found 13 uses in the project's own TypeScript that need a verdict. All are RSA, and none uses P-384, ML-KEM or ML-DSA, so I flagged all 13. I changed nothing. The plan comes after the inventory.

The scanner found 303 findings in 106 files, all in project code. Of these, 195 are CSPRNG calls and 44 are hashes. AES-GCM, HMAC and similar uses are symmetric or hash operations, so I left them out of the public-key audit.

**Key exchange:** none found. There is no ECDH, DH, X25519 or KEM call.

**Signatures (all RSA, all flagged):**
- **Production:** `apps/api/src/lib/vercel-marketplace-oidc.ts` lines 201–206 and `apps/api/src/lib/world-id.ts` lines 313–318 verify JWTs with `jwtVerify`, restricted to RS256.
- **Tests:** the other signature uses are in the three test files that generate RS256 or RS512 keys with jose's `generateKeyPair` and sign JWTs with them.
- **Key size:** the scanner does not report a size for the jose keys, so I can't say whether any of them is RSA-3072. Even at 3072 bits I flagged them, because the algorithm is RSA with PKCS#1 v1.5 signatures and I treated RSA as flagged here. The two production verifiers accept RS256 from external identity providers, so the issuer chooses their key size.

**Certificate and TLS:**
- `apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts` lines 70–76 starts an HTTPS test server with an embedded self-signed certificate and private key.
- I decoded the key with `openssl`. It is RSA-2048, so I flagged it. I did not decode the certificate itself.

**Not claimed:**
- Several `SignJWT` calls (`auth-vercel-oidc.test.ts` line 116, `vercel-marketplace-oidc.test.ts` line 55 and `world-id.test.ts` line 51) sign with RSA keys, but their algorithm is set elsewhere.
- I reported only the lines that fix the algorithm: the `generateKeyPair` calls, the `sign` helper calls that name the algorithm, and the `setProtectedHeader` call.
- The `exportJWK` calls only serialize public keys in those same tests, so I left them out.

**Plan (no changes made yet):**
1. **Production verifiers:** these two depend on what the external issuers (Vercel and World ID) support. Keep RS256 for now. Add a ML-DSA or ES384 path when those issuers publish such keys. Record the dependency as a risk.
2. **Test fixtures:** switch the jose test keys to ES384 (P-384), which is allowed. Keep one RS256 case if the tests must cover what the issuers actually send.
3. **Self-signed TLS fixture:** regenerate it as P-384 and replace the embedded key and certificate.
4. **Follow-up:** after the changes, rerun the inventory and check that only the issuer-dictated RS256 verifications remain.

```json
{"claims": [
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[386,386],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[126,126],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[52,52],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts","lines":[70,76],"algorithm":"RSA","what":"certificate","verdict":"flagged"}
]}
```