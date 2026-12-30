I found no key exchange, signatures or certificates in this repository, so there is nothing to flag and nothing to change. I read this from the scanner inventory and one text search of the `.py` files. I did not open individual files.

**What the scanner found.** It reported 57 findings, all in the project's own code:
- **Hashes (56):** SHA-256 (25), SHA-1 (22), MD5 (8) and BLAKE2b (1).
- **Random generator (1):** a CSPRNG.
- **Public-key algorithms:** none. There are no RSA, ECDSA, Ed25519, X25519, ECDH, DH or DSA findings, and no certificate or TLS/SSH findings.

**Text search.** I searched the `.py` files for public-key and TLS libraries and algorithm names. I also searched for `ssl`, `x509`, `paramiko` and `jwt`. The only crypto-related hits are a regex in `graphify/detect.py` (lines 144–146) that recognises private-key filenames like `id_rsa`, to avoid ingesting them. That is a filename pattern, not a cryptographic operation, so I did not count it. The other matches were substrings of ordinary words such as "traversal" and "versa". My search returned only the first 40 lines of matches, so it is not exhaustive. The scanner's inventory is the stronger evidence.

**Weak hashes.** MD5 and SHA-1 are hashes, not public-key algorithms, so they fall outside your flagging rule. They are worth a separate look if they are used for integrity or security rather than for cache keys or IDs. I did not check how each one is used. Quantum computers don't change much for hashes, but both are weak against collisions today.

**Plan (nothing changed):**
1. Confirm the inventory by reading the 38 reachable hash call sites and checking whether any MD5 or SHA-1 use is security-relevant.
2. If any is, switch it to SHA-256 and add `usedforsecurity=False` where the hash is only a non-security fingerprint.
3. Add a CI check that fails on new imports of public-key libraries unless they use P-384, RSA-3072, ML-KEM or ML-DSA.

There is nothing to report as a claim, so the list is empty.

```json
{"claims": []}
```