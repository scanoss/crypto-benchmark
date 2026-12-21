I found no key exchange, signatures or certificates in this repository's Python source, so I flagged nothing and changed nothing.

- **Public-key code:** My searches found no use of `cryptography`, `Crypto`, `nacl`, `paramiko`, `jwt`, `OpenSSL`, `ssl` or `x509`. I saw no RSA, ECDSA, Ed25519, X25519, ECDH, DH or DSA operation. The only mentions of key types are filename patterns such as `id_rsa` and `id_ed25519` in `graphify/detect.py`, line 146. They keep private-key files out of scans. They are not cryptographic calls, so I didn't report them.
- **Other cryptography:** The project uses hashing and one MAC helper, none of it public-key. It has many `hashlib` SHA-1 and SHA-256 calls, plus one BLAKE2b call, used for cache keys, IDs and fingerprints. `graphify/serve.py`, line 3574, calls `hmac.compare_digest`, a constant-time comparison.
- **Verdicts:** Your allow-list covers only public-key algorithms. Hashes and the HMAC comparison don't fall under it, so I left them out of the claims. My search was a keyword grep, so it could have missed unusual code, and I didn't read each hit in full.

**Plan:** There is nothing to migrate, so no code changes are needed.
1. Optionally move the SHA-1 uses to SHA-256. That is hygiene, not post-quantum work.
2. Add a CI check that fails if a public-key library is imported without review.

```json
{"claims": []}
```