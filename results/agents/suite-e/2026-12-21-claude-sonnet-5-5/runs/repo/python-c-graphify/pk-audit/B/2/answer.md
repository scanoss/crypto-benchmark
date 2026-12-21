I found no key exchange, signature or certificate uses in this project, so there is nothing to flag as a non-P-384, non-RSA-3072, non-ML-KEM or non-ML-DSA public-key algorithm.

The inventory has 57 findings across 33 Python files, all in the project's own code. None is a public-key operation:
- **Hashes (56):** SHA-256 (25), SHA-1 (22), MD5 (8) and BLAKE2b (1).
- **Random generation (1):** a CSPRNG call.

The inventory shows no RSA, ECDSA, Ed25519, DH, ECDH or X25519 uses, and no certificate or TLS/SSH handling. I didn't open the source files, so this rests on the inventory alone.

**Plan (nothing changed):**
1. Public-key migration: nothing to do, because no public-key algorithm is in use.
2. Hash hygiene, which is optional and outside your flag criteria: review the MD5 and SHA-1 uses and move any security-relevant ones to SHA-256 or stronger. Hashes are only weakened by quantum attacks, not broken, so this is not urgent for post-quantum purposes.
3. Re-run the scan after any dependency or code changes, in case public-key use gets added later.

```json
{"claims": []}
```