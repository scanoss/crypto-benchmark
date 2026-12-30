**No public-key cryptography that a quantum computer breaks appears in this repository, according to the inventory.** I found no RSA, ECDSA, Ed25519, DH, ECDH or X25519 call, and no key generation, certificate handling, or TLS/SSH setup. That covers all 50 findings across 19 files, all in the project's own code.

What the inventory does show:
- **Symmetric MAC (28 findings plus the HMAC-labelled `jwt.verify` calls):** `jsonwebtoken` `sign` and `verify` with a shared string secret (`JWT_SECRET`), and `@fastify/cookie` `sign` and `unsign` with `COOKIE_SECRET`. This is HMAC-SHA-256, a symmetric construction. Grover's algorithm only halves its effective strength, so it is not a quantum break.
- **Nine findings labelled "signature":** these are all `jwt.verify(token, JWT_SECRET)` calls. They are HMAC verification with a shared secret, not public-key signatures. Examples are `api/src/plugins/auth.ts:93` and `api/src/routes/protected/challenge.ts:1036`. The scanner tagged them as signatures without naming an algorithm, but the call shape (string secret, no key pair) shows they are HMAC.
- **Hashes:** SHA-256 at `api/src/utils/drip-campaign.ts:12` and `api/src/utils/index.ts:30`, and MD5 at `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js:10-11`. The MD5 call produces a content digest. It is weak for collision resistance, but quantum computers do not specifically break it.
- **Random number generation:** `randomUUID`, `randomBytes` and `getRandomValues` calls. These are not public-key operations.

**Readiness:** nothing here needs migrating to post-quantum algorithms. The one thing to watch is that JWTs are signed with a shared HMAC secret. If the project later moves to asymmetric JWTs (RS256 or ES256), those would become quantum-vulnerable. This is a limit of the scan: it only sees calls in source files. TLS, SSH, or certificates handled by the platform, a reverse proxy, or third-party services such as Auth0 would not show up.

```json
{"claims": []}
```