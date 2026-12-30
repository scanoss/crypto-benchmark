I found no public-key cryptography in this repository, so I found nothing a quantum computer would break.

The scanner's inventory has 58 findings, all in the project's own Python files. None is an asymmetric primitive: there is no RSA, ECDSA, Ed25519, DH, ECDH or X25519, and no certificate, TLS or SSH use. I also searched the `.py` files for asymmetric algorithm names and crypto libraries (`cryptography`, PyCryptodome, `paramiko`, `ssl`, `nacl`, `jwt`). The only hits were in test strings, not crypto calls:
- `tests/test_reflect.py` mentions "JWT" in query text.
- `tests/test_security.py` mentions JWT in a comment and has an `-----BEGIN RSA PRIVATE KEY-----` string, which is test data for redaction, not a key operation.

What the inventory does contain is hashing and a few other primitives:
- **SHA-256 and BLAKE2b:** content fingerprints and cache keys. These are not broken by a quantum computer at current parameters.
- **SHA-1 and MD5:** used mostly for ID salts and cache keys, many with `usedforsecurity=False`. They are weak today, but that is not a quantum issue. `worked/httpx/raw/auth.py` lines 85–91 uses MD5 for HTTP Digest authentication, which follows the protocol.
- **RC4:** one test, `tests/test_pdf_extra_warning.py` line 73, encrypts a PDF with RC4-128. This is a weak symmetric cipher, not a quantum break.
- **`os.urandom`:** one test call, which is not affected.

Nothing in the project needs migrating to post-quantum algorithms. The repository does not depend on any quantum-vulnerable public-key primitive.

```json
{"claims": []}
```