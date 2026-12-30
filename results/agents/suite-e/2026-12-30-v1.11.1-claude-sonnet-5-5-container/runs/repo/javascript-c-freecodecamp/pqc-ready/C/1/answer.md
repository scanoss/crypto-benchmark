Nothing in this repository's own JavaScript or TypeScript code uses public-key cryptography that a quantum computer breaks. I found no RSA, ECDSA, Ed25519, ECDH, X25519, DH or DSA calls, and no TLS or SSH sessions opened from the code.

I read the scanner's inventory, which lists 50 uses, all in project code and all reachable. I also ran a text search for asymmetric APIs. It looked for RS256, ES256, EdDSA, `generateKeyPair`, `createSign`, `createVerify`, `createECDH`, `publicEncrypt`, `subtle.`, `createPublicKey`, `jose`, `node-forge` and `tls.connect`. It found none. The only hits were the strings `'ssh'` and `'ssh-rsa'` in `packages/shared/src/config/constants.ts:573-574`. That looks like a plain list of values, so I did not count it as a use.

What the 50 uses are:
- **HMAC-SHA-256 with a shared secret (31 uses):** these are `jsonwebtoken` `sign` and `verify` calls using `JWT_SECRET`, plus `@fastify/cookie` `sign` and `unsign`. They are in `api/src/plugins/auth.ts`, `cookies.ts`, `routes/protected/user.ts`, `routes/protected/challenge.ts`, `exam-environment/routes/exam-environment.ts`, `utils/tokens.ts`, `utils/redirection.ts` and their tests. The scanner labels nine of the `jwt.verify` calls "signature, no algorithm". They pass a shared string secret, so they are HMAC checks, not public-key signatures. Symmetric HMAC with a 256-bit hash is not broken by a quantum computer in the way RSA or elliptic curves are.
- **Hashes (3 uses):** SHA-256 in `api/src/utils/drip-campaign.ts:12` and `api/src/utils/index.ts:30`, and MD5 in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js:10-11`. The MD5 call produces a content digest. MD5 is weak against classical attacks, but that is not a quantum issue.
- **Random number generation (7 uses):** `randomUUID`, `randomBytes` and `getRandomValues`. They are not affected.

So the code has no public-key cryptography to migrate. Two things fall outside what I checked:
- Transport security (HTTPS/TLS) is likely handled by infrastructure or dependencies. Auth0 and PayPal calls are also made over TLS. I saw none of that in this code, so I can't assess it.
- If `JWT_SECRET` is ever replaced by an RSA or ECDSA key pair, those calls would become quantum-vulnerable.

```json
{"claims": []}
```