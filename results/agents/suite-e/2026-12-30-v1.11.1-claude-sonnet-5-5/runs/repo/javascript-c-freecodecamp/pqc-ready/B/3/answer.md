No. The inventory shows no public-key cryptography that a quantum computer breaks, so I'm reporting nothing. The repository has nothing to migrate from RSA, ECC or Diffie-Hellman, but that is not the same as being ready for post-quantum cryptography.

The scanner found 50 uses, all in the project's own code. They break down as follows:

- **HMAC-SHA-256 and HMAC (31 uses):** These are symmetric, so Grover's algorithm only halves their effective strength. They remain acceptable.
- **CSPRNG (7 uses):** Random number generation is not affected.
- **SHA-256 and MD5 (3 uses):** These are hashes and not public-key cryptography. MD5 is weak against classical attacks, so it is worth replacing anyway.
- **Signature (9 uses):** All nine are `jwt.verify(token, JWT_SECRET)` calls from `jsonwebtoken`. They are in these files:
  - `api/src/exam-environment/routes/exam-environment.ts`
  - `api/src/plugins/auth.ts` (two calls)
  - `api/src/routes/protected/challenge.ts`
  - `api/src/utils/redirection.ts`
  - three test files
  
  Each one passes a shared secret string, not a public key. That makes them HMAC-based JWTs (HS256), which are symmetric. They don't use RSA, ECDSA or EdDSA. I read this from the call sites and did not check the signing algorithm in the code.

The scanner found no RSA, ECDSA, Ed25519, ECDH, DH or DSA keys, and no TLS or SSH contexts. It only sees calls in the project's own code. Any public-key cryptography that sits in dependencies, in the runtime TLS stack or at a load balancer would not appear here.

If the JWTs were ever switched to asymmetric algorithms such as RS256 or ES256, those calls would become quantum-vulnerable.

```json
{"claims": []}
```