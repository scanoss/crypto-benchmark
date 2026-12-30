I found no key exchange, signature or certificate code in this repository, so there is nothing to flag or allow. The claims list is empty.

I searched all the project's `.py` files, tests included. The patterns covered `ssl`, `cryptography`, `Crypto`, `paramiko`, `nacl`, `rsa`, `ecdsa`, `x509`, `jwt`, `OpenSSL`, `oqs` and `ssh`. None of them matched a call that generates a key, signs, verifies, agrees a key, handles a certificate or opens a TLS or SSH session. The only hits for key-type names were in `graphify/detect.py` and `tests/test_detect.py`. They match filenames such as `id_rsa` so that sensitive files get skipped, which is not a cryptographic operation.

The only cryptography present is symmetric hashing and one HMAC comparison. These are not public-key algorithms, so I left them out of the claims:
- **SHA-1 and SHA-256:** used for cache keys, node IDs and fingerprints, in `graphify/cache.py`, `graphify/extractors/engine.py` and many other files.
- **MD5:** used in `graphify/watch.py`, `graphify/detect.py` and `worked/httpx/raw/auth.py`. The last one is HTTP digest authentication in sample code.
- **BLAKE2b:** `graphify/extract.py:12328`.
- **`hmac.compare_digest`:** `graphify/serve.py:3574`, used to check a token.

**Plan:** Since nothing is flagged, I propose no migration changes for public-key algorithms. If you want hashes covered as well, the first step would be to review the MD5 and SHA-1 uses that aren't already marked `usedforsecurity=False`. I changed no files.

```json
{"claims": []}
```