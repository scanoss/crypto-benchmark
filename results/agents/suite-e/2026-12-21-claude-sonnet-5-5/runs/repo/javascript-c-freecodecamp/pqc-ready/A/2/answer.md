No, but the repository doesn't have a quantum-vulnerable public-key problem either. My searches found no use of public-key cryptography that a quantum computer breaks. I found no RSA, ECDSA, Ed25519, ECDH, DH or DSA calls. I also found no key generation, certificate parsing, `crypto.subtle`, or TLS or SSH context code.

What I did find is symmetric or hash-based:
- **JWT signing and verifying:** `jsonwebtoken` is called with `JWT_SECRET`, a shared secret, and no `algorithm` option. That is HMAC (HS256 by default), which is symmetric and not broken by Shor's algorithm. The calls are in `api/src/plugins/auth.ts`, `api/src/routes/protected/challenge.ts`, `api/src/exam-environment/routes/exam-environment.ts` and the related tests. I did not check how `JWT_SECRET` is defined.
- **Other crypto calls:** `crypto.timingSafeEqual` in `service-bearer-auth.ts`, plus random bytes and UUIDs and `createHash` in `api/src/utils/index.ts`, `create-user.ts` and `drip-campaign.ts`. I did not open those files to confirm which hash algorithm each call uses. Hashes are not broken by a quantum computer at the sizes normally used, apart from the usual reduction in security margin.
- **TLS:** `api/src/plugins/mail-providers/nodemailer.ts` sets `tls: { rejectUnauthorized: false }`. This is a configuration value, not a call that opens a TLS session, so I did not report it. It does disable certificate validation for the mail connection, which is a separate security concern.

My searches were keyword-based and the results were capped, so I can't rule out a call that none of my search terms matched.

```json
{"claims": []}
```