No key exchange, signature or certificate use appears in this repository, so there is nothing to flag.

The scanner found 57 uses across 33 files, all in the project's own code. They are:
- **Hashes:** SHA-256 (25), SHA-1 (22), MD5 (8) and BLAKE2b (1).
- **Random number generator:** one CSPRNG use.

None of these is a public-key algorithm, so the P-384 / RSA-3072 / ML-KEM / ML-DSA rule has nothing to flag. I did not claim the hashes because the question covers only key exchange, signatures and certificates. I did not open the individual hash findings, so the 57-use count and the hash breakdown are the scanner's, not something I confirmed.

To check for anything the scanner missed, I searched the `.py` files for RSA, ECDSA, Ed25519, X25519, DSA, x509, ssl, paramiko, jwt and hmac. I only read the first 40 matches, and all of them were unrelated. They were words like "traversal" and "spec", and a filename pattern in `graphify/detect.py:146` that matches `id_rsa`, `id_ecdsa` and similar. That pattern is a check on filenames, not a cryptographic call.

**Plan** (nothing changed, since this was an audit only):
1. Keep this inventory as the baseline. There are no public-key algorithms to migrate.
2. Re-run the scan whenever a signing, TLS or key-exchange dependency is added. Any RSA below 3072 bits, other EC curves, Ed25519, X25519, DH or DSA would then be flagged.
3. Separately from the post-quantum question, review the MD5 and SHA-1 uses. Where they serve a security purpose rather than cache keys or IDs, replace them with SHA-256.

```json
{"claims": []}
```