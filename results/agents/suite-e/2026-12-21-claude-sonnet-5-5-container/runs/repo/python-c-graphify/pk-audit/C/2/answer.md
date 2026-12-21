I found no key exchange, signatures or certificates in this repository, so nothing is flagged and I have no claims to report.

**What I checked**
- The crypto inventory has 57 findings, all in the project's own Python files (none from dependencies). Every one is a hash call except a single `os.urandom` call.
- The hashes are MD5 (8), SHA-1 (22), SHA-256 (25) and BLAKE2b (1).
- The `os.urandom` call is in `tests/test_office_limits.py`.
- A text search of the `.py` files found no imports of `cryptography`, `Crypto`, `Cryptodome`, `nacl`, `paramiko`, `ssl`, `jwt`, `OpenSSL`, `ecdsa`, `rsa` or `oqs`. It also found no `ssl.SSLContext`, `ssl.create_default_context` or `ssl.wrap_socket` calls.
- No RSA, ECDSA, Ed25519, X25519, DH, DSA, ML-KEM or ML-DSA operations, and no TLS/SSH contexts, appear anywhere.

**Out of scope for your question**
- Your flag rule covers public-key algorithms only. The hash uses are not public-key, so I left them out of the claims.
- MD5 and SHA-1 are weak as hashes, but they are used for non-security purposes such as ID salts, cache keys and file digests. Many already pass `usedforsecurity=False`.
- The MD5 digest-auth code in `worked/httpx/raw/auth.py` is an unreachable sample, not part of the application.

**Plan**
No migration changes are needed, and I changed no files. For later:
1. Add a CI check that fails if public-key crypto is introduced outside P-384, RSA-3072, ML-KEM or ML-DSA.
2. Optionally pass `usedforsecurity=False` to the remaining SHA-1 and MD5 calls, or move them to SHA-256. That is hygiene only and has no post-quantum effect.

```json
{"claims": []}
```