I found no uses of quantum-vulnerable public-key cryptography in this repository's own JavaScript and TypeScript source. I searched it for the usual RSA, elliptic-curve, Diffie-Hellman, DSA, certificate and TLS/SSH calls and libraries. The search was pattern-based, so it could miss a call written in an unusual way.

- **JWTs:** The `jsonwebtoken` calls (`jwt.sign`, `jwt.verify`) all use a shared secret, `JWT_SECRET`. I saw no `algorithm` option, so the library default applies, which is HMAC (HS256). HMAC is symmetric, and a quantum computer does not break it in the way it breaks public-key schemes. That covers `api/src/plugins/auth.ts`, `api/src/utils/tokens.ts`, `api/src/utils/redirection.ts`, `api/src/routes/protected/user.ts` and `challenge.ts`, `api/src/exam-environment/routes/exam-environment.ts`, and the test files.
- **Other matches:** The `RSA` match in `client/src/templates/Challenges/components/help-modal.tsx` is a forum link constant. `'curve25519-sha256'` in `packages/shared/src/config/constants.ts` sits in a list of reserved words. Neither is a cryptographic call.

So there is nothing in the project's own code to migrate. TLS for the web server and database is presumably handled outside this source, by the platform or by dependencies, and I did not audit either.

```json
{"claims": []}
```