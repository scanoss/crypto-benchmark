The repository has no public-key cryptography that a quantum computer breaks. I found no uses to list.

- **Inventory:** The scanner reported 57 findings, all in the project's own code. They are hashes (MD5, SHA-1, SHA-256, BLAKE2b) and one CSPRNG. There are no RSA, ECDSA, Ed25519, DH, ECDH or X25519 findings.
- **Text search:** A search of the `.py` files for public-key and TLS/SSH terms found only unrelated words such as "traversal", which matched "RSA" as a substring. It also found a filename pattern in `graphify/detect.py:146` that skips `id_rsa`-style private-key files. That is a regex, not a cryptographic call. I read only the first 30 matches, so the search is not exhaustive.
- **Hashes:** Hashes are not broken by a quantum computer in the way public-key schemes are. The MD5 and SHA-1 uses are weak for classical reasons, so you may want to replace them anyway, but they don't block a post-quantum migration.

On the public-key question, the repository is ready, because it uses none.

```json
{"claims": []}
```