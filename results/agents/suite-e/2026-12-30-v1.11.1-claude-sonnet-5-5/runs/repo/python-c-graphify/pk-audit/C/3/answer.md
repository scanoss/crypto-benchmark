I found no public-key cryptography in this repository, so there is nothing to flag or mark allowed. The inventory has 58 findings in 34 files, all in the project's own code. None of them is key exchange, a signature or a certificate.

- **Inventory contents:** 56 hash uses (SHA-256, SHA-1, MD5, BLAKE2b), one RC4 stream cipher and one CSPRNG. None is a public-key algorithm, so none is flagged.
- **Cross-check:** I searched the `.py` files for RSA, ECDSA, Ed25519, X25519, ECDH, DSA, DH, X.509, TLS/SSL, paramiko, OpenSSL, ML-KEM and ML-DSA.
  - The only hits were an `"ssl"` entry in a list of stdlib module names (`resolution.py`) and `ssl-server` labels in test fixtures.
  - There was also a `Math.sign` call inside JavaScript test text (`test_export.py`) and a fake `BEGIN RSA PRIVATE KEY` string in `test_security.py`.
  - None of these is a cryptographic call.
- **Claims:** The claims list is empty because the scope covers only key exchange, signatures and certificates. The hash, RC4 and CSPRNG findings are outside it, so I didn't turn them into claims.

**Plan (no files changed):**
1. No public-key migration is needed, because there is nothing to replace with P-384, RSA-3072, ML-KEM or ML-DSA.
2. Separately, review the MD5, SHA-1 and RC4 uses. These are legacy primitives, not public-key ones. Check whether any are security-relevant, as opposed to cache keys or IDs, and move those that are to SHA-256 or better. Drop RC4 where it is used.
3. Add a CI check that fails if public-key crypto is introduced outside the allowed set.

```json
{"claims": []}
```