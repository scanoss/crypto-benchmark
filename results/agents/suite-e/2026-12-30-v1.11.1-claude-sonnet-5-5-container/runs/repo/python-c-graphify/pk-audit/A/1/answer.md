I found no public-key cryptography in this repository, so there are no claims to flag or allow. I searched all the Python files, tests included, and no tool results showed any key exchange, signature or certificate use. The searches covered:
- imports of `ssl`, `cryptography`, `Crypto`, `paramiko`, `nacl`, `jwt`, `OpenSSL`, `ecdsa`, `rsa` and `oqs`;
- calls to `generate_private_key`, `load_pem_*`, `.sign(`, `.verify(` and `.exchange(`;
- TLS context creation.

The only hit was a JavaScript `Math.sign` call inside a test string, which is not a cryptographic use.

**What the code does use:** hashing only, for cache keys, IDs, fingerprints and change detection. Examples are `hashlib.sha256` in `cache.py`, `cluster.py` and `export.py`, `hashlib.sha1` in `ids.py` and `engine.py`, and `hashlib.md5(usedforsecurity=False)` in `detect.py`. Your question was about public-key algorithms, so I left these out of the claims. They are not public-key and don't carry a verdict. I only partly read the hashing results, which were cut off at 100 lines, so this list isn't complete.

`detect.py` lines 144–146 contain the strings `id_rsa`, `id_dsa` and similar. They are filename patterns used to skip private-key files, not key operations, so I didn't count them.

**Plan:** I haven't changed anything, since there is nothing to migrate on the public-key side. If you want the hashes handled too, the steps would be:
1. Confirm that none of the SHA-1 and MD5 uses is security-relevant. Most already pass `usedforsecurity=False` or are commented as non-security.
2. Optionally move the remaining SHA-1 uses, such as `ids.py:90` and `export.py:668`, to SHA-256 if you want a uniform policy. That would change generated IDs and invalidate caches.
3. Add a CI grep that fails if public-key imports other than P-384, RSA-3072, ML-KEM or ML-DSA appear later.

```json
{"claims": []}
```