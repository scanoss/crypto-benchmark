I found no key exchange, signature or certificate code in this repository's Python files, so there is no public-key algorithm to flag. I searched for `cryptography`, `Crypto.`, `ssl`, `paramiko`, `jwt`, `nacl`, `rsa`, `ecdsa`, `ed25519` and `x25519`. I did not read each file in full.

**What the search found:**
- **Hashing only.** The project uses `hashlib` SHA-1, SHA-256, MD5 and BLAKE2b for cache keys, IDs and file fingerprints. Examples are `graphify/cache.py`, `graphify/ids.py` and `graphify/watch.py`. These are not public-key algorithms and the question only asks about those, so I left them out of the claims.
- **One MAC-related call.** `graphify/serve.py:3574` calls `hmac.compare_digest` to compare an auth token. It only does a constant-time comparison and no MAC is computed, so I did not count it as a use.
- **Name pattern only.** `graphify/detect.py:146` has a regex matching `id_rsa` and similar key filenames. It is a pattern, not a call, so it is not a use.
- **Bundled sample code.** `worked/httpx/raw/auth.py` uses MD5 for HTTP digest authentication. It is also a hash, not a public-key algorithm.

**Plan (nothing changed):**
1. Nothing needs migrating for key exchange, signatures or certificates, since none exist.
2. If you want weak hashes cleaned up as well, the weak ones are SHA-1 and MD5, mostly used as non-security identifiers. Switching them to SHA-256 would change existing cache and ID values.
3. Add a check to flag any future import of a public-key library that is not P-384, RSA-3072, ML-KEM or ML-DSA.

```json
{"claims": []}
```