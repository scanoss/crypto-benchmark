The inventory shows no use of public-key cryptography that a quantum computer breaks, so there is nothing to migrate in that sense. This covers the project's own Python code only, and it rests on the scanner's inventory rather than a manual read of the source.

- **What the scanner found:** 57 findings across 33 files. They are 56 hash calls (SHA-256 ×25, SHA-1 ×22, MD5 ×8, BLAKE2b ×1) and one CSPRNG.
- **Public-key search:** I searched for signature, key-agreement and public-key-encryption findings, and each search returned nothing. That rules out RSA, ECDSA, Ed25519, DH, ECDH and similar.
- **Hashes and CSPRNG:** Shor's algorithm doesn't break these, so they are not part of the list you asked for.
- **Weak hashes, a separate issue:** MD5 and SHA-1 are already weak against classical attacks. That is outside the post-quantum question, but worth cleaning up separately.

```json
{"claims": []}
```