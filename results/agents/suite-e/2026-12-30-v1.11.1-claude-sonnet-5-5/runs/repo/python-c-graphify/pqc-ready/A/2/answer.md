I found no use of quantum-vulnerable public-key cryptography in this repository's Python source, tests included. I searched for RSA, ECDSA, ECDH, Ed25519, X25519, DH and DSA. I also searched for the `cryptography`, PyCrypto, PyNaCl and paramiko libraries, key generation, PEM loading, certificates, and `ssl` contexts or TLS. Nothing matched.

The only cryptography the project calls is hashing, plus one HMAC comparison. A quantum computer doesn't break these in the way it breaks public-key schemes:
- **SHA-256, SHA-1, MD5 and BLAKE2b:** `hashlib` is used in `cache.py`, `cluster.py`, `export.py`, `extract.py`, the extractors, `watch.py` and others. It is used for cache keys, IDs and fingerprints. SHA-1 and MD5 are weak against classical attacks, but that is a separate problem from post-quantum readiness.
- **HMAC:** `serve.py:3574` calls `hmac.compare_digest` to check a token. It is a constant-time comparison, not a public-key operation.
- **Test fixtures:** `tests/test_security.py:567` contains the text `BEGIN RSA PRIVATE KEY`. It is a string used to test redaction, not a cryptographic call.

So the repository has no public-key cryptography that needs migrating. I only inspected the project's own `.py` files. Any TLS that happens inside dependencies, for example in HTTP clients, is outside this audit.

```json
{"claims": []}
```