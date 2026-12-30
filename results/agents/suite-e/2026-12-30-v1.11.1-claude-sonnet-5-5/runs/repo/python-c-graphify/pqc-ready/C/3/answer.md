I found no use of public-key cryptography in this repository, so nothing in it is broken by a quantum computer. The inventory lists 58 findings, and none of them is a public-key operation:

- **Hashes:** SHA-256 (25), SHA-1 (22), MD5 (8) and BLAKE2b (1). Quantum attacks only weaken hashes modestly. SHA-1 and MD5 are weak against classical attacks already, but that is separate from post-quantum readiness.
- **Stream cipher:** one use of RC4, which is a classical weakness and not a quantum one.
- **Random number generator:** one CSPRNG use.

A text search of the Python files found no RSA, ECDSA, Ed25519, DH, DSA, TLS or SSH calls. It only matched `id_rsa` and similar names in a filename blocklist in `graphify/detect.py` (lines 144–146). That list is a regex of secret-file names, not a cryptographic call. The other search matches were words like "traversal" and "serialization".

On post-quantum readiness, there is nothing to migrate. Separately, you may want to replace the MD5, SHA-1 and RC4 uses for classical security reasons.

```json
{"claims": []}
```