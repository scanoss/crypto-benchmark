The repository has no public-key cryptography that a quantum computer breaks, so I found nothing to migrate. I based this on the scanner inventory and did not open the source files to confirm.

- **Signature findings:** the scanner lists 9 signature findings. All are `jsonwebtoken.verify` calls using a shared secret (`JWT_SECRET`, or `secret` in `api/src/utils/redirection.ts`). They are in `exam-environment.ts`, `auth.ts`, `challenge.ts`, `redirection.ts` and three test files. With a shared secret, JWT signing uses HMAC, which is symmetric. A quantum computer does not break it in the way it breaks RSA or ECDSA.
- **Other findings:** the remaining 41 are HMAC-SHA-256, SHA-256, MD5 and CSPRNG calls. None is public-key cryptography.
- **What the scanner did not find:** no RSA, ECDSA, Ed25519, DH or ECDH use, and no key exchange or public-key encryption.
- **Side note:** the one MD5 hash is weak, but that is a classical weakness, not a quantum one.

```json
{"claims": []}
```