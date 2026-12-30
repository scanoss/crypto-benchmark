I found no use of quantum-vulnerable public-key cryptography in this repository's own JavaScript and TypeScript. That covers RSA, ECDSA, EdDSA, DH/ECDH and X25519, and it covers certificates and TLS/SSH contexts. I got this from the scanner inventory, which has 50 findings, all in project code. I also ran a source search for key generation, sign/verify, ECDH/DH, RSA encryption, WebCrypto `subtle`, X.509 and TLS calls, and it found none.

What the code does use:
- **JWT signing and verification:** `jsonwebtoken` `sign` and `verify` with a shared `JWT_SECRET` string. That is HMAC-SHA-256, a symmetric MAC. The scanner labels the `verify` calls "signature", but a shared-secret `verify` is the HMAC check. Examples are `api/src/plugins/auth.ts:48,93,153`, `api/src/utils/tokens.ts:13` and `api/src/routes/protected/user.ts:762,1011`. Test files use the same pattern.
- **Signed cookies:** `@fastify/cookie` sign and unsign (HMAC-SHA-256) in `api/src/plugins/cookies.ts:27,40`.
- **Hashes:** SHA-256 in `api/src/utils/index.ts:30` and `api/src/utils/drip-campaign.ts:12`, and MD5 in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js:10-11`. MD5 is weak, but it is not broken by a quantum computer in the way public-key schemes are, so it needs no post-quantum migration.
- **Random generation:** `randomUUID`, `randomBytes` and `getRandomValues`. This is not public-key cryptography.

In `packages/shared/src/config/constants.ts:573-574`, `ssh` and `ssh-rsa` are only string constants in a list. They are not calls.

Two caveats:
- **Symmetric strength:** HMAC-SHA-256 and SHA-256 are not broken by Shor's algorithm. Grover's algorithm halves their effective strength, which still leaves them adequate.
- **Outside this scan:** TLS, certificates and SSH are probably handled by infrastructure or by dependencies, such as Auth0 and PayPal over HTTPS. This scan doesn't cover them, and neither does this answer.

On the code in scope, the repository has nothing to migrate and is ready.

```json
{"claims": []}
```