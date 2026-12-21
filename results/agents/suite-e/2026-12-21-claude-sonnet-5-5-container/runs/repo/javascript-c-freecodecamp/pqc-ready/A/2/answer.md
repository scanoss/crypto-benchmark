I found no use of public-key cryptography that a quantum computer breaks in this repository's own JavaScript or TypeScript source. I searched with pattern greps and read the matching crypto call sites. I did not read every file, so a use that my patterns missed is possible.

What the code does use is quantum-tolerant:
- **JWT signing and verification** (`jsonwebtoken`): `jwt.sign` and `jwt.verify` are called with a shared `JWT_SECRET`, for example in `api/src/plugins/auth.ts` lines 48, 93 and 153. That is an HMAC secret, not an RSA or ECDSA key pair. No algorithm is set at these call sites. I did not look at how `JWT_SECRET` is defined or at the `jsonwebtoken` defaults, so I'm assuming the default HMAC algorithm (HS256).
- **Cookie signing** (`fastifyCookie.sign` with `COOKIE_SECRET`) is also a shared-secret scheme.
- **SHA-256 hashing**: `createHash('sha256')` in `api/src/utils/drip-campaign.ts` line 12 and `api/src/utils/index.ts` line 30. SHA-256 is not broken by a quantum computer.
- **Random values and comparison**: `randomBytes` and `randomUUID`, and `timingSafeEqual` in `api/src/plugins/service-bearer-auth.ts` line 48. None of these are public-key operations.

I found no key generation, asymmetric signing or verification, Diffie-Hellman or elliptic-curve key agreement, RSA encryption, certificate handling, or direct TLS or SSH setup. TLS for the deployed service is presumably handled outside this source, so it isn't visible here.

On the question of readiness, there is nothing in this code that needs migrating for post-quantum purposes. The repository does not yet use any post-quantum algorithms either.

```json
{"claims": []}
```