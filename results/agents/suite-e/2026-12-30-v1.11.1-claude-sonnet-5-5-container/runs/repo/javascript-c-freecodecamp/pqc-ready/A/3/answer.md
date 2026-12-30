I found no quantum-vulnerable public-key cryptography in this repository's JavaScript and TypeScript source. I searched with pattern matching and didn't read each file in full.

- **Public-key calls:** I found no RSA, ECDSA, ECDH, Ed25519, X25519, DH or DSA calls. I also found no Node `crypto` key-generation, sign, verify or public-key encrypt calls, and no WebCrypto `subtle` calls.
- **Other libraries and TLS:** I found no `node-forge`, `elliptic` or `jsrsasign`, and no TLS or SSH context creation.
- **Text matches that are not uses:**
  - `client/src/templates/Challenges/components/help-modal.tsx` has a constant named `RSA`. It is a forum link.
  - `packages/shared/src/config/constants.ts` has the strings `'ssh'` and `'ssh-rsa'`, which are configuration values.
- **JWT:** The `jsonwebtoken` calls (`jwt.sign` and `jwt.verify`) all use a shared secret, `JWT_SECRET`. I didn't see an algorithm option in any of them, so they default to HMAC (HS256). That is symmetric, so a quantum computer doesn't break it the way it breaks public-key schemes.
- **Hashing and random bytes:** `node:crypto` is imported for hashing and random values, such as `createHash`, `randomBytes` and `randomUUID`. These aren't public-key operations either.

The repository has no public-key cryptography that needs migrating to post-quantum algorithms. Any TLS is presumably handled outside this code, by the deployment or the platform.

```json
{"claims": []}
```