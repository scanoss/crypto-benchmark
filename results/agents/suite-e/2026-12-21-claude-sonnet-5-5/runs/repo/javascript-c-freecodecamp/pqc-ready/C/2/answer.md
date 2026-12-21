I found no public-key cryptography that a quantum computer breaks in this repository, so there is nothing to list with file and line. That is not the same as ready for post-quantum cryptography. I didn't check for the use of quantum-safe algorithms, and I didn't audit the code beyond the scanner findings and one pattern search.

- **Scanner inventory:** it has 54 findings, all in the project's own code. The signature findings are 12 `jsonwebtoken` `jwt.verify(..., JWT_SECRET)` calls. The rest are HMAC-SHA-256, SHA-256, MD5 and random-number generation. None is RSA, ECDSA, EdDSA, DH or ECDH.
- **JWT verification:** these calls verify tokens with a shared secret, which means HMAC (HS256). That is symmetric, so Shor's algorithm doesn't break it. The calls are in `api/src/plugins/auth.ts` and `api/src/routes/protected/challenge.ts`. They are also in `api/src/routes/protected/user.test.ts`, `api/src/utils/redirection.ts` and a few other files.
- **My own check:** a search of the JavaScript and TypeScript source for asymmetric APIs and names found nothing. I searched for `RS256`, `ES256`, `EdDSA`, `generateKeyPair`, `createSign`, `createVerify`, `publicEncrypt`, `createECDH`, `createDiffieHellman`, `X25519`, `ed25519` and `subtle.`. The only hit was a forum URL constant named `RSA` in `client/src/templates/Challenges/components/help-modal.tsx`, which isn't a cryptographic call.
- **Not covered:** the scanner sees only calls in source code. TLS is probably terminated outside the application (hosting, CDN or load balancer), and any quantum-vulnerable key exchange or certificates there are outside this audit.

```json
{"claims": []}
```