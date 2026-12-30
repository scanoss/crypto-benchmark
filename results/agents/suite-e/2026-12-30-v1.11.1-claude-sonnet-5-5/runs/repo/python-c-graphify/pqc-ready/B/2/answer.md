The repository has no public-key cryptography that a quantum computer breaks. That is the full inventory of 58 findings in the project's own code, and none of them is RSA, ECDSA, Ed25519, DH, ECDH, DSA or any other public-key operation. I did not check for TLS or SSH contexts separately. The inventory lists none.

What the scanner did find:
- **Hashes:** SHA-1, SHA-256, MD5 and BLAKE2b, all through `hashlib`. They are used for cache keys, node IDs, file fingerprints and HTTP Digest authentication in `worked/httpx/raw/auth.py`. Shor's algorithm does not apply to hashes. SHA-256 is fine against quantum attacks, and SHA-1 and MD5 are weak for classical reasons. None of them needs post-quantum migration.
- **Other:** one `os.urandom` call and one RC4 PDF-encryption call, both in tests. Both are symmetric or random-number operations, so neither is quantum-breakable public-key cryptography.

So the repository has nothing to migrate to post-quantum algorithms today. The list of quantum-broken public-key uses is empty.

```json
{"claims": []}
```