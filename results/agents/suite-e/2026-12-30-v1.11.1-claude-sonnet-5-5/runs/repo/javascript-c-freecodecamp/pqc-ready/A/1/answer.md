I found no use of quantum-vulnerable public-key cryptography in this repository's own JavaScript and TypeScript source. I searched with pattern matches only and did not read the files that matched, so I haven't confirmed each use below by reading the code. The search results show the following:

- **Tokens:** The code uses `jsonwebtoken` (`jwt.sign`, `jwt.verify`) with a shared string, `JWT_SECRET`. That is HMAC, a symmetric scheme. A quantum computer doesn't break it in the way it breaks RSA or elliptic curves. Examples are `api/src/plugins/auth.ts` and `api/src/routes/protected/user.ts`. I found no `RS256`, `ES256` or `EdDSA` algorithm setting.
- **Hashing and randomness:** `createHash('sha256')` in `api/src/utils/drip-campaign.ts`, `timingSafeEqual` in `service-bearer-auth.ts`, and `randomUUID` and `randomBytes` elsewhere. None of these is public-key cryptography.
- **TLS:** `api/src/plugins/mail-providers/nodemailer.ts:76` sets `tls: { rejectUnauthorized: false }`. This is a configuration value, not a call that opens a TLS session, so I didn't count it. It does turn off certificate checking for mail, which is worth a separate look.
- **No other asymmetric code:** I found no RSA, ECDSA, Ed25519, X25519, ECDH, DH or DSA calls. I also found no key generation, `createSign`, `publicEncrypt`, WebCrypto `subtle` calls, or SSH, PGP, forge or elliptic libraries. The only "RSA" match is a forum link constant in `help-modal.tsx`.

**Readiness:** The source has nothing to migrate to post-quantum algorithms. The TLS that protects traffic in transit (HTTPS, the database) is handled outside this code. It is not visible here, so I can't assess it.

```json
{"claims": []}
```