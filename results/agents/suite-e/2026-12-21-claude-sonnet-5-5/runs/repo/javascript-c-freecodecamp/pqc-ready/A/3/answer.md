The repository doesn't use any public-key cryptography that a quantum computer breaks. I searched the project's own JavaScript and TypeScript source for signing, key generation, key agreement, public-key encryption, TLS and SSH calls and found none. The search was a single keyword pass, so a call that avoids those keywords could have been missed.

What the search did find is symmetric or hash-based, which the question does not count:
- **JWT:** `jsonwebtoken` calls `jwt.sign` and `jwt.verify` with a shared `JWT_SECRET`, for example in `api/src/plugins/auth.ts` and `api/src/utils/tokens.ts`. I did not open these files to check the algorithm. If no algorithm is passed, the library's default is HMAC-SHA256, which is symmetric.
- **Hashing:** `createHash('sha256')` in `api/src/utils/drip-campaign.ts`.
- **Random values and comparison:** `randomUUID`, `randomBytes` and `timingSafeEqual`.

The string `'ssh-rsa'` in `packages/shared/src/config/constants.ts` is a constant in a list, not a call, so it isn't a use.

```json
{"claims": []}
```