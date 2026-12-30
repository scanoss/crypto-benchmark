I found no public-key cryptography in this repository that a quantum computer breaks. The scanner inventory has 58 findings across 34 files, all in the project's own code. They are:
- hashes: SHA-256, SHA-1, MD5 and BLAKE2b
- one RC4 stream cipher
- one CSPRNG

None of these are RSA, ECDSA, Ed25519, DH, ECDH or X25519. I also searched the Python files for public-key libraries and algorithm names (RSA, ECDSA, Ed25519, X25519, DSA, paramiko, `cryptography.hazmat`, PyCryptodome, nacl). The only matches were a Python standard-library module list that includes `ssl`, test strings that mention JWT, and a fake RSA key in a redaction test (`tests/test_security.py`, line 567). None of those perform a cryptographic operation.

So there is nothing here to migrate to post-quantum algorithms. Grover's algorithm only weakens symmetric ciphers and hashes, and the hashes here (SHA-256, BLAKE2b) are still adequate against it.

Separately from the quantum question, these weak primitives are worth replacing for classical reasons:
- MD5: 8 findings
- SHA-1: 22 findings
- RC4: 1 finding

I haven't listed them as claims because they aren't broken by a quantum computer.

```json
{"claims": []}
```