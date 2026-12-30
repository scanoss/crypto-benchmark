I found no key exchange, signature or certificate use in this repository's Python source, so there is nothing to flag and nothing to change. The plan below is therefore empty.

I searched all `.py` files, tests included. The search covered `ssl`, `cryptography`, `Crypto`, `OpenSSL`, `paramiko`, `jwt`, `nacl`, `ecdsa` and `rsa`. It also covered `generate_private_key`, `load_pem`, `.sign(` and `.verify(`, and key-exchange and certificate calls. The only matches were these:
- **`hmac.compare_digest`** in `graphify/serve.py:3574`. It compares a provided value with an expected one in constant time. It is not a public-key operation, so I left it out.
- **`Math.sign`** in `tests/test_export.py:1296`. This is JavaScript inside a test string, not a cryptographic call.
- **Hash calls** (SHA-1, SHA-256, MD5, BLAKE2b) in several files, such as `graphify/cache.py`, `graphify/detect.py` and `graphify/ids.py`. They are used for cache keys, IDs and change detection. They aren't public-key algorithms, so they fall outside the key exchange, signature and certificate inventory. I did not list them as claims.

I did not read the files that matched only on the `id_rsa` and `secrets` patterns in `graphify/detect.py`. They are filename filters for skipping secret files, not cryptographic calls.

**Plan (no changes needed):**
1. No P-384, RSA-3072, ML-KEM or ML-DSA migration work applies here, because no public-key algorithm is in use.
2. If you want hashes covered as well, I can inventory the SHA-1 and MD5 calls. They are not public-key uses, and most are marked `usedforsecurity=False` or are non-security IDs.

```json
{"claims": []}
```