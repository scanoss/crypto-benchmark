I found no use of quantum-vulnerable public-key cryptography in this project's Python source, tests included. I searched for RSA, ECDSA, Ed25519, X25519, ECDH, DH and DSA. I also searched for TLS and SSH APIs (`ssl`, `paramiko`), crypto libraries (`cryptography`, `Crypto`, `nacl`, `OpenSSL`, `jwt`) and key-generation calls.

- **Key-file name patterns:** `graphify/detect.py:146` has a regex that matches names like `id_rsa` and `id_ed25519`. It only flags those files as sensitive. It doesn't generate, parse or use a key, so it isn't a use.
- **Test strings:** `tests/test_security.py:567` has a fake "RSA PRIVATE KEY" string. It is test data for secret redaction, not a crypto operation.
- **Hashing and sockets:** The code imports `hashlib`, `hmac` and `socket`. Hashes and MACs aren't broken by a quantum computer in the way public-key schemes are, so I didn't list them. I also saw no TLS context opened through `socket`.
- **Excluded code:** `worked/httpx/raw/auth.py` imports `hashlib`. It looks like sample or vendored code, and it is hashing only anyway.

So nothing here needs to migrate to post-quantum algorithms. I based this on text searches, not on reading every file. A call made through a wrapper I didn't search for could be missing.

```json
{"claims": []}
```