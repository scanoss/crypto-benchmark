I found no use of quantum-vulnerable public-key cryptography in this repository's Python source. That covers RSA, ECDSA, ECDH, DH, DSA, Ed25519 and X25519, whether for signatures, key exchange or encryption. The audit is by pattern search, not a full read of all 687 files.

- **Public-key libraries:** there are no imports or calls from `cryptography`, `Crypto`, `nacl`, `paramiko`, `jwt`, `OpenSSL` or `rsa`. I also found no `generate_private_key`, `load_pem` or `.sign(`/`.verify(` calls and no `SSLContext`/`create_default_context`.
- **Mentions that are not uses:** hits for "rsa", "ssh" and "ssl" are strings, comments or test fixtures, not crypto calls:
  - `graphify/detect.py` has a sensitive-file filter that matches names like `id_rsa` and `.ssh`.
  - `tests/test_security.py:567` has a fake PEM header string.
  - `graphify/extractors/resolution.py:3156` has `"ssl"` in a list of stdlib module names.
- **Hashing and HMAC:** the code uses `hashlib` in many modules, and `hmac` in `graphify/serve.py` around line 3565. Quantum computers do not break these the way they break public-key schemes, so I did not list them. I did not check which hash algorithms they use.
- **Network:** `socket` is imported in `graphify/security.py`, `graphify/llm.py` and one test. I saw no TLS context created directly. Any HTTPS goes through dependencies, which are out of scope.

The repository has no public-key crypto of its own to migrate. Its only exposure is the TLS that its dependencies and HTTP clients use.

```json
{"claims": []}
```