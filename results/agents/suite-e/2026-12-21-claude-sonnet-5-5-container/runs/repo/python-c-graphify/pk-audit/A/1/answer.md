I found no public-key cryptography in this repository's Python source, tests included. The sweep covered `ssl`, `cryptography`, `Crypto`, `paramiko`, `nacl`, `rsa`, `ecdsa`, `x509`, `jwt` and `ssh`. It found no key generation, key exchange, signing, verification, certificate handling, or TLS or SSH sessions. Nothing is flagged and nothing is allowed, so the claims list is empty.

The searches did hit these things, and none of them is a public-key use:
- **Hashing:** `hashlib` calls (SHA-1, SHA-256, MD5, BLAKE2b) generate IDs, cache keys and fingerprints. Examples are `graphify/cache.py`, `graphify/ids.py` and `graphify/watch.py`. These are hashes, not key exchange, signatures or certificates, so I left them out of the inventory.
- **MAC comparison:** `graphify/serve.py:3574` calls `hmac.compare_digest` to check a token. It compares two values and doesn't compute a MAC or use a public-key algorithm.
- **Text only:** `id_rsa` and `.ssh` appear in `detect.py` and `tests/test_detect.py` as filename patterns for sensitive files. There are no key operations there.
- **Out of scope:** `worked/httpx/raw/auth.py` uses MD5 for HTTP digest authentication. It looks like sample or vendored data, not the project's own code, and it isn't public-key anyway.

**Plan** (nothing has been changed):
1. Keep the weak hashes out of any security role. SHA-1 and MD5 are used for non-security IDs, and some calls already pass `usedforsecurity=False`. Setting that flag on the remaining calls would make the intent clear and keep them working on FIPS builds.
2. Add a CI check, such as a grep for `cryptography`, `ssl`, `paramiko` and `Crypto`. It would catch any public-key code added later, which should then be limited to P-384, RSA-3072, ML-KEM or ML-DSA.
3. Check non-Python files and dependencies separately. They were outside this audit's scope.

```json
{"claims": []}
```