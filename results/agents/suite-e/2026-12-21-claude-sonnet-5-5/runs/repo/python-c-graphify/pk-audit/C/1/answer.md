The scanner found no public-key cryptography in this project, and a source search turned up none either. I did not change any files.

**Inventory (57 findings, all in project code)**
- **Key exchange:** none.
- **Signatures:** none.
- **Certificates:** none.
- **Other primitives:** hashes (MD5, SHA-1, SHA-256, BLAKE2b) and one CSPRNG. These are not public-key algorithms, so the flag rule doesn't apply to them.
- **Search check:** I searched the `.py` files for RSA, ECDSA, Ed25519, X25519, SSL, x509, paramiko and JWT. The only hits were the words "traversal" and "spec" and a regex in `graphify/detect.py` (line 146). That regex matches SSH key filenames such as `id_rsa`, so the tool can skip them. It doesn't perform any cryptographic operation.

**Flagged:** nothing. No public-key algorithm is in use, so none is outside P-384, RSA-3072, ML-KEM or ML-DSA.

**Plan**
1. No post-quantum migration work is needed for key exchange, signatures or certificates.
2. Separately from the public-key question, I'd review the 8 MD5 and 22 SHA-1 uses. If any is used for integrity or security rather than caching or identifiers, I'd move it to SHA-256.
3. Keep checking new dependencies and code for TLS, SSH or signing use, since none exists now.

Because there are no public-key uses, the claims list is empty.

```json
{"claims": []}
```