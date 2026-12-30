The scanner found no key exchange (ECDH, DH or X25519) in the project. It found RSA signatures, which are all flagged, and one self-signed TLS fixture. All 15 signature findings come from RSA-based JWT (`jose`) code. Nothing uses P-384, ML-KEM or ML-DSA, so nothing is allowed.

**Inventory**
- **Signatures:** RS256 and RS512 across the Vercel OIDC and World ID code, plus their tests.
  - Production verification is in `apps/api/src/lib/vercel-marketplace-oidc.ts:201-206` and `apps/api/src/lib/world-id.ts:313-318`, both `jwtVerify` with `algorithms: ["RS256"]`.
  - The rest are test-only: `generateKeyPair` and `SignJWT` calls in the three `__tests__` files.
- **Key generation and keys:** `jose.generateKeyPair("RS256")` and `("RS512")` in tests, with the public keys exported through `exportJWK`. These are RSA keys of unspecified size.
- **Certificate and TLS:** `https.createServer` with `SELF_SIGNED_KEY` and `SELF_SIGNED_CERT` in `apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts:70-76`. I did not decode the key. From the PEM length (lines 11-39) it looks like RSA-2048, which is an inference. The algorithm is flagged either way, because RSA-2048 is not RSA-3072.
- **Not public-key:** AES-256-GCM, HMAC-SHA-256 and SHA-256 are symmetric or hash uses. They are outside the public-key check and are not claimed.

**Flag rule.** The scanner gives no RSA key size for the `jose` calls. `generateKeyPair("RS256")` defaults to 2048 bits in `jose`, which is my knowledge of the library and not something I saw in this repository. I flagged all of them as RSA. Any RSA-3072 use in the project would be allowed, but I saw none.

**Plan (no changes made yet)**
1. Production: decide with Vercel and World ID, whose tokens these are, whether they will issue ES384 (P-384) or ML-DSA JWTs. RS256 verification is bound to the issuer's signing algorithm. Widen the `algorithms` lists to accept the new algorithm alongside RS256 during the transition, then drop RS256.
2. Tests: switch the key generation (`generateKeyPair("RS256")`, `generateKeyPair("RS512")`) and the `alg` headers to ES384. Update both the RS256 and RS512 cases, including the "wrong algorithm" tests.
3. TLS fixture: regenerate the self-signed certificate as P-384, or at least RSA-3072.
4. Re-run the scanner afterwards and confirm no flagged claims remain.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,206],"algorithm":"RSA","what":"signature","verdict":"flagged"},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,318],"algorithm":"RSA","what":"signature","verdict":"flagged"},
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
{"component":"","file":"apps/api/src/__tests__/snips/v2/scrape-skip-tls.test.ts","lines":[70,76],"algorithm":"RSA","what":"certificate","verdict":"flagged"}
]}
```