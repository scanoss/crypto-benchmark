This repository has no public-key cryptography that a quantum computer breaks, so it has nothing to migrate for post-quantum purposes.

- **Inventory:** The scanner found 58 uses of cryptography, all in the project's own code. They are hashes (MD5, SHA-1, SHA-256, BLAKE2b), one RC4 stream cipher and one CSPRNG. None is RSA, ECDSA, Ed25519, DH, ECDH or X25519.
- **Source search:** I searched the Python files for those algorithm names and for TLS, SSH and asymmetric-crypto APIs. I found only unrelated text:
  - "ssl" appears in a list of standard-library module names.
  - "ssl-server" appears in a test label.
  - An RSA private key header appears as test data in `tests/test_security.py`, line 567. It is a string for a secret-detection test, not a cryptographic call.
- **Other weak primitives:** MD5, SHA-1 and RC4 are weak against classical attacks, but not because of quantum computers. They are outside the public-key question you asked, so I didn't list them. Grover's algorithm only halves the effective strength of symmetric ciphers and hashes, and SHA-256 remains acceptable.

```json
{"claims": []}
```