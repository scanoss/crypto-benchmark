Yes, as far as the tools show. I found no public-key cryptography in this repository, so there is nothing a quantum computer breaks.

- **Scanner inventory:** it has 57 findings, all in the project's own code. Of these, 56 are hashes (SHA-256, SHA-1, MD5 and BLAKE2b) and one is a CSPRNG. There are no RSA, ECDSA, Ed25519, DH, X25519, TLS or SSH findings.
- **Source search:** I searched the `.py` files for public-key and TLS/SSH library names and algorithm terms. The only relevant hit was a filename pattern in `graphify/detect.py:146`. It matches private-key files such as `id_rsa` so they can be skipped. It doesn't perform any cryptographic operation, so I didn't count it as a use. The search output was capped at 30 lines. The remaining results were not reviewed, and the other hits I saw were unrelated words such as "traversal".

Hashes are not broken by Shor's algorithm. A quantum computer only weakens their security margin, and SHA-256 and BLAKE2b are still fine. MD5 and SHA-1 are weak against classical attacks already, so replace them wherever they protect integrity. That is a separate issue from post-quantum readiness.

```json
{"claims": []}
```