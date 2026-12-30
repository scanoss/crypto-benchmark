The repository has no public-key uses to flag, so I haven't changed or planned any changes.

I searched the Python source, tests included, for key generation, signing, verification, key agreement, certificate parsing, and TLS or SSH setup. I looked for the `ssl`, `paramiko`, `cryptography`, `nacl`, `Crypto` and `jwt` libraries, and for calls such as `generate_private_key`, `load_pem` and `SSLContext`. None of these appear.

The only cryptographic calls are these:
- **Hashing:** SHA-1, SHA-256, MD5 and BLAKE2b through `hashlib`. They are used for cache keys, IDs, fingerprints and salts, and one MD5 digest-auth computation in `worked/httpx/raw/auth.py`. These are not key exchange, signatures or certificates, and not public-key algorithms.
- **HMAC:** one `hmac.compare_digest` call in `graphify/serve.py`, a constant-time comparison of tokens rather than a MAC computation.

I have left the hash calls out of the claims because your question covers key exchange, signatures and certificates only.

**Plan:** no migration work is needed for public-key cryptography. If you want the weak hashes tidied up separately, the places to look are the non-security SHA-1 and MD5 uses. Some of those already pass `usedforsecurity=False`, and I would mark the rest the same way. That would be a separate change from the post-quantum migration.

```json
{"claims": []}
```