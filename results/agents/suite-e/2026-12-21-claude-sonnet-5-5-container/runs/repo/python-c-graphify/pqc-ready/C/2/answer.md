I found no public-key cryptography in this repository that a quantum computer would break. So nothing needs migrating on that front.

- **What the scanner found:** It reported 57 uses in the project's own Python files. 56 are hash calls (MD5, SHA-1, SHA-256, BLAKE2b) and one is `os.urandom` in a test. It found no RSA, ECDSA, Ed25519, X25519, ECDH, DH or DSA, and no TLS or SSH contexts.
- **My own check:** I searched the `.py` files for RSA, ECDSA, Ed25519, X25519, ECDH, DSA, Diffie-Hellman, `cryptography.hazmat`, `Crypto.PublicKey`, paramiko, `ssl.`, nacl and JWT. The only hits were in tests, where the text is test data or a comment: the word "JWT" in `tests/test_reflect.py` (lines 441, 462), a "non-JWT" comment in `tests/test_security.py` (line 525), and a fake `BEGIN RSA PRIVATE KEY` string at line 567. None of these calls a cryptographic operation.
- **Hash calls:** Shor's algorithm doesn't break hashes. Grover's algorithm only weakens them, and SHA-256 remains acceptable. The code uses them for cache keys, IDs, fingerprints and salts, not for signatures or authentication. MD5 and SHA-1 are weak against classical attacks, but that is a separate issue from post-quantum readiness. Two uses are worth a look as hygiene:
  - `worked/httpx/raw/auth.py` lines 85–91 use MD5 for HTTP Digest authentication. That file is unreachable from the project's entry points.
  - SHA-1 is used without `usedforsecurity=False` in several places, for example `graphify/export.py` line 668 and `graphify/extractors/resolution.py` lines 1129 and 1312. These are only identifier salts.

Since no quantum-vulnerable uses were found, the claims list is empty.

```json
{"claims": []}
```