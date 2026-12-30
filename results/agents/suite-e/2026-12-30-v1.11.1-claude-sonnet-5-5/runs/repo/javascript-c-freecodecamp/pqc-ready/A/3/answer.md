I found no public-key cryptography in this repository that a quantum computer breaks, so I'm reporting no claims. I searched the project's JavaScript and TypeScript source, tests included, using pattern searches only. I didn't read any file in full.

- **JWT signing and verification:** `api/src/plugins/auth.ts` (lines 48, 93, 153), `api/src/exam-environment/routes/exam-environment.ts` (line 143) and the tests call `jsonwebtoken` with a shared `JWT_SECRET`. I didn't confirm the algorithm, but with a shared secret it is symmetric (HMAC-based), not RSA or ECDSA. Grover's algorithm only weakens symmetric primitives modestly, so I didn't count these.
- **Cookie signing:** `fastifyCookie.sign` and `unsign` in `api/src/plugins/cookies.ts` use a shared `COOKIE_SECRET`. This is also symmetric.
- **Timing-safe comparison:** `crypto.timingSafeEqual` in `api/src/plugins/service-bearer-auth.ts` (line 48) compares tokens. It is not a public-key operation.
- **Nodemailer TLS option:** `api/src/plugins/mail-providers/nodemailer.ts` (line 76) only sets `rejectUnauthorized: false`. It's a configuration value, not a call that opens a TLS session. It does disable certificate verification, which is worth fixing separately from the post-quantum question.
- **Other searches:** I found no key generation, RSA, ECDSA, ECDH, Diffie-Hellman, Ed25519, X25519, WebCrypto, `node-forge`, `jose` or SSH usage. The only "RSA" match is a forum link constant in `help-modal.tsx`.

The code doesn't use quantum-vulnerable public-key algorithms directly. Any TLS to the database, to Auth0 or to browsers happens in infrastructure and dependencies outside this scope. Those connections would still need a post-quantum review.

```json
{"claims": []}
```