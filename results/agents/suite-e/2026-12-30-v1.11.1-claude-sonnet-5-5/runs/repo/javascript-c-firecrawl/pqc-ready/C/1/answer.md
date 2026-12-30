**The repository is not ready for post-quantum cryptography.** It uses RSA (RS256 and RS512 JWT signatures), which a quantum computer breaks. I found no ECC, DH or other public-key use.

Two kinds of use are involved:
- **Production code:** two places verify RS256 JWTs with `jose`. The Vercel Marketplace OIDC check is at `apps/api/src/lib/vercel-marketplace-oidc.ts:201-203`. The World ID token check is at `apps/api/src/lib/world-id.ts:313-316`. Both accept only RS256, so migrating means moving the identity providers' tokens to a post-quantum or hybrid signature scheme. The scanner didn't flag either call as vulnerable. I found them by searching the source, and I read only the grep output for each, not the surrounding code. I report them as RSA verifications on that basis.
- **Test code:** the tests generate RSA key pairs and sign tokens with RS256 and RS512. These are the 17 findings the scanner flagged as vulnerable. Each key-pair line yields two findings, an RSA signature and the private key, so they appear as one claim per line below. The test findings are in `auth-vercel-oidc.test.ts`, `vercel-marketplace-oidc.test.ts` and `world-id.test.ts`.

The rest of the cryptography is not affected by quantum attacks. That covers SHA-256, SHA-1, HMAC-SHA-256, AES-GCM, AES-CBC, AES-ECB and random number generation. AES-128 keeps a reduced but still adequate margin, and SHA-1 and AES-ECB are weak for other reasons.

Some key-generation lines (such as `auth-vercel-oidc.test.ts:100`) also have a nearby `exportJWK` call that I did not claim separately.

```json
{"claims": [
{"component":"","file":"apps/api/src/lib/vercel-marketplace-oidc.ts","lines":[201,203],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/lib/world-id.ts","lines":[313,316],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[100,100],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[344,344],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[384,384],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/controllers/__tests__/auth-vercel-oidc.test.ts","lines":[386,386],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[23,23],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[24,24],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[120,120],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/vercel-marketplace-oidc.test.ts","lines":[126,126],"algorithm":"RSA","what":"signature","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[31,31],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"apps/api/src/lib/__tests__/world-id.test.ts","lines":[52,52],"algorithm":"RSA","what":"signature","verdict":""}
]}
```