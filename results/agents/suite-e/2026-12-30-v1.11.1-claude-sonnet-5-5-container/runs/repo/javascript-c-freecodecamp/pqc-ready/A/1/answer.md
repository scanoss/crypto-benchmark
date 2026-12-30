I found no use of quantum-vulnerable public-key cryptography in this repository's JavaScript and TypeScript source, so there is nothing to migrate. I searched with Grep for these patterns:
- Node `crypto` signing, key-agreement and key-generation calls, and RSA/EC/DH public-key encryption.
- WebCrypto `subtle` calls.
- Libraries such as forge, elliptic, jsrsasign and jose.
- TLS, X.509 and SSH calls.
- The algorithm names RSA, ECDSA, ECDH, Ed25519 and X25519.

The only cryptography I found is `jsonwebtoken`, used in `api/src/` for the following:
- **Signing:** `jwt.sign(..., JWT_SECRET)` in `plugins/auth.ts:48`, `utils/tokens.ts:13` and `routes/protected/user.ts:762` and `:1011`.
- **Verifying:** `jwt.verify(..., JWT_SECRET)` in `plugins/auth.ts:93` and `:153`, `routes/protected/challenge.ts:1036`, `exam-environment/routes/exam-environment.ts:143` and `utils/redirection.ts:25`.

Each call passes a single secret string and no `algorithm` option, so these are symmetric HMAC tokens (the library default is HS256). A quantum computer does not break HMAC in the way it breaks RSA or elliptic curves, so I did not report them. I did not open the `JWT_SECRET` definition, so I haven't confirmed it is a plain string and not a key. The mentions of "RSA" in `client/src/templates/Challenges/components/help-modal.tsx` are a forum link name. The `ssh-rsa` string in `packages/shared/src/config/constants.ts` is a configuration value. Neither is a cryptographic call.

The repository has no public-key exposure to a quantum computer in its own code. TLS is probably terminated outside the application code, so I could not assess it.

```json
{"claims": []}
```