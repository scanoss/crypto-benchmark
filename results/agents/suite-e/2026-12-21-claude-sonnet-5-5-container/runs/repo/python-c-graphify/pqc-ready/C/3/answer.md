I found no public-key cryptography in this repository, so there are no uses for a quantum computer to break and nothing to list with file and line.

- **What the scanner found:** It reported 57 uses, and all of them are hashes or random-number generation. The hashes are SHA-1 (22), SHA-256 (25), MD5 (8) and BLAKE2b (1). The one random-number use is `os.urandom` in a test. None of these is public-key cryptography, so none is a quantum-breakable use. Grover's algorithm only weakens hashes, and SHA-256 stays acceptable.
- **My own search:** I searched the Python source for RSA, ECDSA, Ed25519, X25519, DSA, `cryptography.hazmat`, PyCryptodome public-key modules, paramiko, `ssl` and JWT libraries. I found no calls. The only hits were the word "JWT" in test strings (`tests/test_reflect.py` lines 441 and 462), a comment (`tests/test_security.py` line 525) and a fake `RSA PRIVATE KEY` string used as redaction test data (`tests/test_security.py` line 567). Those are text, not cryptographic operations.
- **Not post-quantum cryptography:** The repository doesn't use any post-quantum algorithms either. It doesn't need them, because it has no public-key cryptography to replace.
- **Unrelated hash issues:** MD5 and SHA-1 are used for IDs, cache keys and file digests. `worked/httpx/raw/auth.py` also uses MD5 for HTTP digest authentication. These are classical hash weaknesses, not quantum ones, so I haven't listed them as claims.

```json
{"claims": []}
```