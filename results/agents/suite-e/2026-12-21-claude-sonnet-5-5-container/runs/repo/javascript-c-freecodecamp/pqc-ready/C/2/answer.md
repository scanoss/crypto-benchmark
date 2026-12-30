I found no public-key cryptography that a quantum computer breaks in this repository's JavaScript and TypeScript source. So nothing needs migrating for post-quantum purposes today.

The inventory lists 54 uses in the project's own code. I checked each one, and none uses a quantum-vulnerable algorithm:

- **JWT signing and verification (`jsonwebtoken`):** The JWT calls are in `api/src/plugins/auth.ts`, `api/src/utils/tokens.ts`, `api/src/utils/redirection.ts`, `api/src/routes/protected/user.ts` and the tests. Every one uses a shared secret (`JWT_SECRET`) with HMAC-SHA-256. This is symmetric cryptography, so it is not broken by Shor's algorithm. Grover's algorithm only halves its effective strength, and a 256-bit key and hash leave a comfortable margin.
- **Hashing:** There are SHA-256 calls in `api/src/utils/index.ts:30` and `api/src/utils/drip-campaign.ts:12`. There is also an MD5 call for a content digest in `tools/client-plugins/gatsby-source-challenges/create-challenge-nodes.js:10-11`. None of these is quantum-vulnerable. MD5 is weak against classical attacks, and the scanner marks that call unreachable.
- **Random number generation:** `randomUUID`, `randomBytes` and `getRandomValues` are used in several files. These are not public-key operations.

I also searched the source for RSA, ECDSA/ES256, EdDSA, ECDH, Diffie-Hellman, `publicEncrypt`, `generateKeyPair`, `createSign`, WebCrypto `subtle`, `jose`, `node-forge`, `elliptic` and `tweetnacl`. The only hit was a variable named `RSA`, which is a forum link in `help-modal.tsx`.

This covers only the application's own code. TLS is probably handled outside it, by the hosting platform or by Auth0 and PayPal, and the code scan can't see that. The inventory also doesn't cover the dependencies. If you want a full migration picture, check the TLS settings of the deployment and the third-party services.

```json
{"claims": []}
```