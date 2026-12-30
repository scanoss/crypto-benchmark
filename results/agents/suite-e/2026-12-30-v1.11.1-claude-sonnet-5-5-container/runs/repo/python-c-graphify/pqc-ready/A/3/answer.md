I found no use of public-key cryptography that a quantum computer breaks in this repository's Python source, so there is nothing to migrate. Because of that, the claims list is empty.

- **What the code does use:** `hashlib` (imported in many files) and `hmac` (in `graphify/serve.py`). These are hashes and message authentication codes, which are symmetric primitives. Grover's algorithm only weakens them modestly, and SHA-256 or stronger remains adequate.
- **What I searched for:** imports and calls from `cryptography`, `Crypto`, `nacl`, `paramiko`, `ssl`, `jwt` and `OpenSSL`. I also searched for RSA, ECDSA, Ed25519, X25519, DH, DSA and ECDH, for PEM key loading and key generation, and for SSL contexts and certificate verification. None of these appear as a call.
- **Matches that are not uses:** `.ssh` and `id_rsa` appear only as path strings in `graphify/detect.py` and `tests/test_detect.py`, used to flag sensitive files. `ssl` appears in `graphify/extractors/resolution.py` only in a list of standard-library module names. `ssl-server` in `tests/test_languages.py` is a label.
- **Limits of this check:** I did not check which hash algorithms (for example MD5 or SHA-1) are used, because the question asks only about quantum-breakable public-key cryptography. HTTPS calls made through library defaults would not show up as a cryptographic call in this source.

```json
{"claims": []}
```