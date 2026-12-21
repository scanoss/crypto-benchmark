Yes, as far as I can see. I found no use of public-key cryptography in this repository's Python source, so nothing in it is broken by a quantum computer.

- **Public-key calls:** I searched the `.py` files, tests included, for RSA, ECDSA, Ed25519, X25519, ECDH, DH and DSA. I also searched for key generation, signing, verification, PEM or key parsing, and TLS or SSH contexts. I found no calls of that kind.
- **What the search did find:**
  - `hashlib` and `hmac` calls (`graphify/serve.py` imports `hmac`, and many files import `hashlib`). These are hashes and MACs, which a quantum computer doesn't break the way it breaks public-key schemes. I didn't check which hash algorithms they use, for example MD5 or SHA-1.
  - Mentions of `id_rsa`, `id_ed25519` and a `BEGIN RSA PRIVATE KEY` string in `graphify/detect.py` and `tests/test_security.py`. These are patterns used to spot and skip secret files, not calls that do cryptography, so I didn't count them.
- **Limit of the search:** it was pattern-based. I didn't read every file in full, so a use hidden behind an unusual import would not have shown up.

```json
{"claims": []}
```