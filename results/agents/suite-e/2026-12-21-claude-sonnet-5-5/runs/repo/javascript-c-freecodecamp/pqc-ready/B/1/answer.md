The inventory shows no use of quantum-vulnerable public-key cryptography in this repository, so there is nothing to list. That does not make it post-quantum ready. It means there is nothing public-key to migrate. The findings are all in the project's own code (54 across 17 files).

- **Signature findings (12):** All are `jsonwebtoken` `jwt.verify` calls. Each is keyed with `JWT_SECRET` or a literal like `'wrong-secret'`, so they are symmetric HMAC token checks, not RSA or ECDSA signatures. A quantum computer does not break HMAC-SHA-256, though a 256-bit key is the usual guidance. I did not open the source to confirm the signing algorithm. I inferred HMAC from the shared-secret argument.
- **Other findings (9):** These are `jwt.decode` calls, which only parse a token and use no key.
- **Remaining findings:** There are 24 HMAC-SHA-256, 6 CSPRNG, 2 SHA-256 and 1 MD5. None is public-key cryptography. MD5 is weak, but not because of quantum computers.
- **Not seen:** The inventory has no RSA, ECDSA, Ed25519, DH, ECDH or X25519 findings. It has no TLS or SSH findings and no certificate or key-generation findings.

One caveat: the scan only covers calls it detects in the project's JavaScript and TypeScript. If the application gets public-key crypto indirectly, for example through TLS terminated at a proxy or in a dependency, this inventory would not show it.

```json
{"claims": []}
```