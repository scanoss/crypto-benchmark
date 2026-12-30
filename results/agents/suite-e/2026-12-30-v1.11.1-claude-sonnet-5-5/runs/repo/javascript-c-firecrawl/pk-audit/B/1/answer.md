I found no key exchange (ECDH, X25519, ML-KEM) anywhere in the project. I didn't read the source files themselves. This inventory comes entirely from the scanner's findings.

**Signatures: all flagged.** Every signature use is RSA PKCS#1 v1.5 with RS256 or RS512, through `jose`.
- The test files call `generateKeyPair("RS256")` and `generateKeyPair("RS512")`. No modulus length is set, and the scanner shows none. I believe jose defaults to 2048 bits, which is below RSA-3072, but that default comes from my own knowledge of jose and the tools didn't show it.
- The production code verifies RS256 tokens with `jwtVerify`. This happens in `vercel-marketplace-oidc.ts` and `world-id.ts`. The key size comes from the remote JWKS, so I can't confirm it is 3072. I flagged these as well.
- RS256 and RS512 are also not post-quantum, whatever the key size.

**Certificates: flagged.** `scrape-skip-tls.test.ts` starts an HTTPS server with a self-signed key and certificate. The algorithm isn't visible, so I marked it "unknown" and flagged it because it can't be shown to be P-384 or RSA-3072. The scanner's separate protocol and private-key entries for the same call are covered by this one claim.

**Not claimed.**
- The scanner lists the `SignJWT` constructors and the `setProtectedHeader` call as signature findings. I left those out because they don't fix an algorithm on their own, and the `sign` and `generateKeyPair` calls already cover them.
- The AES-GCM, SHA-256, HMAC and random-number findings are symmetric or hash operations, not public-key, so they're outside this question.

**Plan (nothing changed):**
1. Look at the actual key and certificate material, starting with `SELF_SIGNED_KEY` and `SELF_SIGNED_CERT`, and the issuers' JWKS key sizes.
2. Tests: generate RSA keys with `modulusLength: 3072`, or switch to ES384 (P-384). The test keys then match what production accepts.
3. Production: the `algorithms: ["RS256"]` allow-lists are set by the Vercel and World ID issuers. Require RSA of 3072 bits or more, or ES384, if the issuers support it. Otherwise record these as an external dependency.
4. Plan to move to ML-DSA JWTs when jose and the issuers support them. Don't expect that soon.
5. Regenerate the TLS fixture certificate with P-384 or RSA-3072.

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
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts","lines":[70,76],"algorithm":"unknown","what":"certificate","verdict":"flagged"}
]}
```