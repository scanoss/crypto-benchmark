This repository has no public-key cryptography that a quantum computer breaks, as far as the inventory shows. I can't confirm it is ready for post-quantum cryptography from this alone.

The scanner reported 58 findings across 34 Python files, all in the project's own code. None of them is a public-key use: no RSA, ECDSA, Ed25519, DH, ECDH or X25519, and no key generation, signing, key exchange or public-key encryption. The findings are:
- **Hashes (56):** SHA-256 (25), SHA-1 (22), MD5 (8) and BLAKE2b (1). The counts add up to 56.
- **Stream cipher (1):** RC4.
- **Random number generator (1):** a CSPRNG.

Quantum computers don't break any of these in the way they break public-key schemes. They are still worth cleaning up for other reasons:
- MD5, SHA-1 and RC4 are already weak against classical attacks.
- SHA-256 is fine for now.

The scanner only looked for calls it recognises, so a public-key use it doesn't detect would not show up here. I haven't read the source files myself. I also haven't checked TLS or SSH usage beyond what the inventory lists, and it lists none.

```json
{"claims": []}
```