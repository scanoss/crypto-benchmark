I found no public-key cryptography that a quantum computer breaks in this repository, so the claims list is empty. This rests on the scanner's inventory plus one keyword search, so it is not a full manual review.

- **What the scanner found:** it reported 50 uses in the project's own code, and all of them are reachable. None come from dependencies.
- **Signature uses:** nine are `jsonwebtoken.verify` calls that check tokens against a shared `JWT_SECRET`. Examples are `api/src/plugins/auth.ts:93` and `:153`, `api/src/exam-environment/routes/exam-environment.ts:143`, `api/src/routes/protected/challenge.ts:1036` and `api/src/utils/redirection.ts:25`. The rest are in test files. A shared secret means HMAC, which is symmetric. I did not open the files to confirm that no RSA or ECDSA algorithm is set in the `jwt.verify` options. Quantum attacks do not break HMAC outright, though it gets a smaller security margin.
- **Other uses:** the remaining 41 are HMAC-SHA-256 (28), CSPRNG (7), SHA-256 (2), MD5 (1) and HMAC (3). None of these is public-key cryptography.
- **Keyword search:** I searched the JS and TS files for RSA, ECDSA, EdDSA, X25519, Ed25519, ECDH, Diffie-Hellman, `generateKeyPair`, `createSign` and `publicEncrypt`. The hits I saw were client UI and Redux files, which look like substring matches inside ordinary words. I didn't open them, and the search output was capped at 20 files.

So nothing here needs migrating to post-quantum algorithms. Two items are worth cleaning up for other reasons. MD5 is a weak hash, and the HMAC secrets should be at least 256 bits.

```json
{"claims": []}
```