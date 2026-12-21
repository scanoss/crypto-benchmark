No. I found no use of quantum-vulnerable public-key cryptography in this repository's Python source.

I searched all `.py` files for imports of the common crypto libraries: `cryptography`, `Crypto`, `nacl`, `paramiko`, `ssl`, `jwt`, `OpenSSL`, `rsa`, `ecdsa` and similar. I also searched for `ssl.`, `SSLContext`, `generate_private_key` and `load_pem`. None of these turned up. My first, broader search for algorithm names (RSA, ECDSA, Ed25519, X25519, ECDH, DH, DSA) found only the following:

- `graphify/detect.py:144-146` is a regex that recognises private-key filenames such as `id_rsa` so those files can be skipped. It is a filename pattern and does not perform a cryptographic operation.
- The remaining hits were unrelated words such as "traversal", "universal" and "classList".

The only cryptography the code performs is hashing, with SHA-1, SHA-256 and BLAKE2b, used for cache keys, IDs and fingerprints, for example in `graphify/cache.py`, `graphify/cluster.py` and `graphify/extract.py`. Hashes are not broken by Shor's algorithm, so they don't count here. SHA-1 is weak for other reasons, but it is used only for short non-security identifiers.

So the repository has no public-key cryptography that a quantum computer would break, and nothing needs migrating. Because the search was pattern-based, an unusual import alias could in principle have escaped it.

```json
{"claims": []}
```