I found no use of public-key cryptography that a quantum computer breaks in this repository's JavaScript and TypeScript source. I searched all of it, tests included, with pattern searches rather than reading every file.

- **JWT signing and verification:** the `jsonwebtoken` calls in `api/src/plugins/auth.ts` and `api/src/routes/protected/challenge.ts` take a shared secret (`JWT_SECRET`). That makes them symmetric HMAC, not a public-key signature, so they are not broken by a quantum computer. `jwt.decode` doesn't verify anything.
- **Other primitives:** `api/src/plugins/service-bearer-auth.ts` uses `crypto.timingSafeEqual`, which is a comparison and not public-key cryptography.
- **TLS:** the `tls` option in `api/src/plugins/mail-providers/nodemailer.ts` is a configuration value that sets `rejectUnauthorized: false`, not a call that opens a TLS session. It is worth a separate security review but is not a quantum finding.
- **Other searches:** none of the following turned up in the source:
  - key generation or key-agreement calls
  - RSA or elliptic-curve encryption or signing calls
  - RS256, ES256 or other asymmetric JWT algorithms
  - `node-forge`, `elliptic`, `ssh2`, WebCrypto `subtle` or `createServer` calls

The only "RSA" match is a forum-link constant in `help-modal.tsx`, which is not a use.

The repository looks ready on this question, with nothing to migrate in its own code.

```json
{"claims": []}
```