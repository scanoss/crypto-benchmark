I found no use of public-key cryptography that a quantum computer breaks in this repository's Python source. On that narrow question it has nothing to migrate.

I searched the `.py` files for RSA, ECDSA, ECDH, Ed25519, X25519, DH, DSA, `cryptography`, `paramiko`, `ssl`, `SSLContext`, `x509` and key serialization or loading. Apart from comments and strings, none of those terms appear. The `ssl` hits are a standard-library module name in a list and a test label, not calls.

The only cryptographic calls I saw are hashes and one HMAC. A quantum computer does not break these in the way it breaks public-key schemes, so I'm not listing them as claims. They are used for cache keys, IDs and file fingerprints:
- **SHA-256 and SHA-1:** `hashlib.sha256` and `hashlib.sha1` are used throughout, for example in `graphify/cache.py`, `graphify/ids.py` and `graphify/extractors/engine.py`.
- **MD5:** `graphify/watch.py` (lines 1986 and 2012) and `worked/httpx/raw/auth.py` (lines 85–91) call `hashlib.md5`.
- **HMAC:** `graphify/serve.py` imports `hmac` at line 3565.
- **BLAKE2b:** `graphify/extract.py` line 12328 calls `hashlib.blake2b`.
- **Key-like strings:** `graphify/security.py` line 418 has a regex that redacts PEM private keys, and `tests/test_security.py` has fake key text as test data. Neither generates or uses a key.

I did not look for outbound HTTPS calls (for example through `urllib` or `requests`), because I only searched for explicit TLS context creation. Any TLS they open would be handled by the library, not by project code.

```json
{"claims": []}
```