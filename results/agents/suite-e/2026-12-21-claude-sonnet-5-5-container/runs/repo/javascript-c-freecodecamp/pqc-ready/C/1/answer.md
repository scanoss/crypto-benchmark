I found no public-key cryptography that a quantum computer breaks in this repository, so there is nothing to list with a file and line.

The scanner reported 54 uses in the project's own code. I also grepped the JS and TS source for RSA, ECDSA and EdDSA signing, key-pair generation, ECDH, Diffie-Hellman, public-key encryption and WebCrypto `subtle`. That search found nothing. I did not open the individual files, so the verdict rests on the scanner's findings and that search.

What the code does use:
- **JWT signing and verification (`jsonwebtoken`):** every call passes a shared secret string (`JWT_SECRET` or a test secret), which means HMAC-SHA-256. This is symmetric, so Shor's algorithm doesn't apply. Examples are `api/src/plugins/auth.ts:48`, `api/src/utils/tokens.ts:13` and `api/src/utils/redirection.ts:25`. The same pattern appears in the test files.
- **Hashing:**
  - SHA-256 in `api/src/utils/drip-campaign.ts:12` and `api/src/utils/index.ts:30`.
  - MD5 in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js:10-11`. This is a weak hash but not a quantum issue, and the scanner marks it unreachable.
- **Random numbers:** `randomUUID`, `randomBytes` and `getRandomValues` in several files. These aren't public-key operations.

The repository is not blocked on post-quantum migration in its own code. Two caveats:
- **Out of scope:** I didn't look at TLS, SSH or certificates handled outside the JS and TS code. That includes the hosting setup, and the Auth0 and PayPal connections. Those are the places where quantum-vulnerable key exchange is most likely to be in use.
- **Future change:** if the JWTs later move to RS256 or ES256, those calls would become a migration target.

```json
{"claims": []}
```