I found no use of public-key cryptography that a quantum computer breaks in this repository's own JavaScript or TypeScript code. The scanner inventory has 54 findings, and none of them is an asymmetric operation. I also searched the source for RSA, ECDSA, EdDSA, Diffie-Hellman, ECDH, `createSign`, `createVerify`, `publicEncrypt`, WebCrypto `subtle`, `jose`, `node-forge`, TLS and SSH calls. That search found nothing.

What the code does use:
- **JWT signing and verification (`jsonwebtoken`):** 24 sign calls and 12 verify calls use a shared secret (`JWT_SECRET`), so the algorithm is HMAC-SHA-256. For example, `api/src/plugins/auth.ts:48`, `api/src/utils/tokens.ts:13` and `api/src/utils/redirection.ts:25`. Shared-secret HMAC is symmetric, and Grover's algorithm only halves its effective strength. 256-bit keys remain acceptable.
- **Hashes:** SHA-256 at `api/src/utils/index.ts:30` and `api/src/utils/drip-campaign.ts:12`. MD5 at `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js:10-11` is a content digest, and the scanner marks it unreachable. MD5 is weak on its own, but a quantum computer doesn't change that.
- **Random numbers:** `randomUUID`, `randomBytes` and `getRandomValues` are in `create-user.ts`, `donation-verification.ts`, `logger.ts`, `utils/index.ts` and `growthbook-cookie.ts`. These are not affected.
- **String match only:** the only hits from my search were `'ssh'` and `'ssh-rsa'` at `packages/shared/src/config/constants.ts:573-574`. That is a configuration list, not a call, so I'm not counting it.

I didn't check the TLS that terminates outside the application code, such as the hosting platform or the Auth0 service. This answer covers only the application source, and that source has nothing to migrate.

```json
{"claims": []}
```