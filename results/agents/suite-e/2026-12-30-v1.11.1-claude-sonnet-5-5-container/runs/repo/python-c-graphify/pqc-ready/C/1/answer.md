I found no use of public-key cryptography that a quantum computer breaks. That means nothing in this repository needs to be migrated to post-quantum algorithms.

I checked this two ways:
- **Crypto inventory:** The scanner reported 58 findings. All of them are hashes (SHA-1, SHA-256, MD5, BLAKE2b), one `os.urandom` call and one RC4 call. None is RSA, ECDSA, Ed25519, DH, ECDH, X25519 or DSA, and there are no certificates, TLS or SSH contexts.
- **Source search:** I searched the `.py` files for public-key libraries and algorithm names. I looked for `cryptography.hazmat`, `Crypto.`, `paramiko`, `ssl.`, `nacl` and the algorithm names above. The only hits were text in tests: "JWT" in `tests/test_reflect.py` (lines 441, 462) and `tests/test_security.py` (line 525), and a PEM-style `RSA PRIVATE KEY` string in `tests/test_security.py` (line 567). That string is fixture data for a redaction test, not a cryptographic call.

Quantum computers weaken symmetric ciphers and hashes much less than public-key algorithms. These findings are therefore not post-quantum migration items. They have other weaknesses:
- **MD5:** used in the HTTP digest authentication code in `worked/httpx/raw/auth.py` (lines 85–91). It is also used for non-security file and path digests in `graphify/detect.py` and `graphify/watch.py`.
- **SHA-1:** used throughout for ID and salt generation, for example in `graphify/ids.py` and `graphify/extractors/*`.
- **RC4:** one call, in `tests/test_pdf_extra_warning.py` (line 73). The scanner marks it unreachable because it is test code.

So the repository is ready in the sense that it has nothing to migrate.

```json
{"claims": []}
```