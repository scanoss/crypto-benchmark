I found no public-key cryptography in this repository that a quantum computer would break. That covers RSA, ECDSA, Ed25519, X25519, ECDH, DH and DSA.

- **Inventory:** The scanner reported 57 uses in the project's own Python files. 56 are hash calls (SHA-1, SHA-256, MD5 and BLAKE2b). The last is one `os.urandom` call, in a test file. None involves keys, signatures, key exchange, certificates, TLS or SSH.
- **Source search:** I searched the Python files for public-key libraries and primitives (`rsa`, `ecdsa`, `ed25519`, `x25519`, `ssl.`, `paramiko`, `cryptography`, `nacl`, `jwt`). I found no calls. The only hits were two JWT mentions in `tests/test_reflect.py` and `tests/test_security.py` (a comment and test strings). There was also a fake "RSA PRIVATE KEY" text block at `tests/test_security.py:567`, which looks like test data for a redaction check. None of these is a cryptographic call.
- **Hashes:** Hashes are not broken by a quantum computer in the way public-key algorithms are. Grover's algorithm only weakens them somewhat, and SHA-256 stays adequate. The SHA-1 and MD5 uses are already weak against classical attacks, but they look like cache keys, IDs and salts, so they are not a post-quantum issue. They are outside what you asked for, so they are not in the claims list.

So there is nothing in this repository to migrate to post-quantum algorithms. This answer rests on the scanner's inventory plus my search, not on a line-by-line read of every file.

```json
{"claims": []}
```