I found no key exchange, signature or certificate code in this repository, so there is nothing to flag and no claims to report.

- **Inventory:** The scanner reported 58 findings. All of them are hashes (MD5, SHA-1, SHA-256, BLAKE2b), plus one RC4 stream cipher and one CSPRNG. None is a public-key algorithm, so none falls under the P-384, RSA-3072, ML-KEM or ML-DSA rule.
- **Source check:** I searched the `.py` files for RSA, ECDSA, Ed25519, X25519, ECDH, DSA, DH, x509, `ssl`, paramiko, `cryptography.hazmat` and PyCryptodome public-key imports. The only matches were the strings `id_rsa` and `-----BEGIN RSA PRIVATE KEY-----`. They sit in a filename-detection comment in `graphify/detect.py` and in test data in `tests/test_detect.py` and `tests/test_security.py`. They are not cryptographic calls.
- **Out of scope:** The question covers public-key algorithms only. The weak symmetric and hash uses (MD5, SHA-1, RC4) are not part of that rule. I did not check them individually, so they are not reported.

**Plan (nothing changed):**
1. No migration is needed for key exchange, signatures or certificates, because none exist.
2. As a separate hygiene task, I would review the MD5, SHA-1 and RC4 uses. That would mean deciding for each one whether it is security-relevant and moving it to SHA-256 or better where it is.
3. If public-key crypto is added later, it should use P-384, RSA-3072 or larger, ML-KEM or ML-DSA. A check could flag anything else automatically.

```json
{"claims": []}
```