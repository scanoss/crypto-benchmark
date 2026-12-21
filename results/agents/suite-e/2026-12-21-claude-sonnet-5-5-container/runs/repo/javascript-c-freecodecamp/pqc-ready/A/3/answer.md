I found no use of public-key cryptography that a quantum computer breaks. The scan was by search, covering the JavaScript and TypeScript source, tests included. I did not read every file in full.

What the code does use is symmetric or hash-based:
- **JWTs:** `jsonwebtoken` is called with a shared secret (`JWT_SECRET`) and no algorithm option, so it uses the default HS256 (HMAC). The calls are in `api/src/plugins/auth.ts`, `api/src/utils/tokens.ts`, `api/src/routes/protected/user.ts`, `api/src/routes/protected/challenge.ts`, `api/src/exam-environment/routes/exam-environment.ts` and `api/src/utils/redirection.ts`. HMAC is not broken by Shor's algorithm. A larger key size is the usual precaution against Grover's algorithm.
- **Cookie signing:** `fastifyCookie.sign` in `api/src/plugins/cookies.ts` uses a shared secret.
- **Hashing and random values:** SHA-256 in `api/src/utils/drip-campaign.ts`, `crypto.timingSafeEqual` in `service-bearer-auth.ts`, and `randomUUID` and `randomBytes` elsewhere. None of these are public-key operations.

I searched for RSA, ECDSA, Ed25519, X25519, ECDH, DH, `createSign`, `generateKeyPair`, `publicEncrypt`, `RS256`/`ES256`, JWKS, TLS contexts, SSH and X.509. There were no real hits. The only "RSA" match is a forum link constant in client help UI text.

TLS for the HTTPS endpoints is most likely handled by the hosting platform and the external auth provider, not by this repository's code, and I did not see that code. A migration review would need to cover those layers separately.

```json
{"claims": []}
```