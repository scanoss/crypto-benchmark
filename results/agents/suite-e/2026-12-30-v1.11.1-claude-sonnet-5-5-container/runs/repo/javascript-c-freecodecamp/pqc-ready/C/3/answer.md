I found no public-key cryptography that a quantum computer breaks in this repository, so there is nothing to list with file and line numbers. This rests on the scanner's inventory of 50 findings, all in project code, plus one extra search.

- **Signatures:** The 9 findings tagged "signature" are all `jwt.verify` calls in `api/src`. They check tokens with a shared secret (`JWT_SECRET`, or a test secret), which makes them HMAC (symmetric). The matching `jwt.sign` calls are HMAC-SHA-256. Quantum computers don't break HMAC, so none of these need replacing.
- **Cookies:** `@fastify/cookie` signing in `api/src/plugins/cookies.ts` is also HMAC-SHA-256.
- **Hashing and randomness:** The other uses are SHA-256, MD5 and random-number generation (`randomUUID`, `randomBytes`, `getRandomValues`). MD5 in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js` is a weak hash, but it is not a quantum issue.
- **Missed uses:** I searched the JS/TS source for RSA, ECDSA, EdDSA, key-pair generation, sign/verify objects, public-key encryption, ECDH, Diffie-Hellman and `privateKey`. The only hits were two cipher-name strings in `packages/shared/src/config/constants.ts`. They are constants, not calls.
- **Limits:** I did not read the files themselves. I did not check TLS or SSH settings outside JS/TS code, or dependencies. Those could use public-key cryptography that this scan doesn't cover.

The code is not exposed to quantum attacks through its own cryptography calls. Moving to post-quantum algorithms would not change anything here today. If you later move JWTs to asymmetric signing (RS256 or ES256), those calls would need a post-quantum replacement.

```json
{"claims": []}
```