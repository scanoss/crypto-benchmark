I found no use of public-key cryptography that a quantum computer breaks in this repository's Python source. I searched the `.py` files for imports of the common crypto libraries (`cryptography`, `Crypto`, `nacl`, `paramiko`, `ssl`, `jwt`, `OpenSSL`, `rsa`, `ecdsa` and similar) and for TLS context creation. The only hit was `hmac` in `graphify/serve.py`. I did not read every file, so this rests on those searches.

- **Public-key uses:** none found. There is no RSA, ECDSA, Ed25519, DH, ECDH or X25519 key generation, signing, verification or key agreement, and no TLS or SSH context opened.
- **Symmetric and hash uses only:**
  - `graphify/serve.py:3574` calls `hmac.compare_digest`. This is a constant-time comparison of a token, so it is not a public-key operation and Shor's algorithm does not apply.
  - SHA-256 and SHA-1 are used for cache keys and ID fingerprints, for example in `graphify/cache.py`, `graphify/cluster.py`, `graphify/callflow_html.py`, `graphify/_minhash.py` and `graphify/extract.py`. These are hashes, so a quantum computer does not break them in the way it breaks public-key schemes. I am not listing them as claims.
- **Not uses:** the mentions of `id_rsa` and `id_ed25519` in `graphify/detect.py:144-146` are filename patterns used to skip private-key files. They are not cryptographic calls.

On readiness, the repository has no quantum-vulnerable public-key cryptography to migrate. The code does not put any such cryptography in place, but it also does not use any post-quantum algorithm.

```json
{"claims": []}
```