I found no public-key cryptography in this repository, so it has nothing a quantum computer breaks. That means there is nothing to migrate. The answer rests on the scanner's inventory (57 findings across 33 Python files), not on my own reading of the source.

- **Public-key use:** the inventory has no RSA, ECDSA, Ed25519, DSA, Diffie-Hellman, ECDH or X25519. It has no certificate, TLS or SSH findings either.
- **What it does contain:** 56 hash calls and one random-number call.
  - The hashes are SHA-1, SHA-256, MD5 and BLAKE2b. They are used for cache keys, IDs, salts, fingerprints and file digests.
  - The random-number call is `os.urandom`, in a test.
- **Hashes and quantum risk:** a quantum computer does not break these hashes the way it breaks public-key schemes. SHA-256 and BLAKE2b are fine. SHA-1 and MD5 are weak because of classical collision attacks. That is a separate cleanup and has nothing to do with post-quantum migration. Most of these calls look non-security (IDs, cache keys), and several pass `usedforsecurity=False`.
- **Coverage:** the scanner only reports what it detects in Python source. I didn't check for crypto that is loaded dynamically or run outside Python.

```json
{"claims": []}
```