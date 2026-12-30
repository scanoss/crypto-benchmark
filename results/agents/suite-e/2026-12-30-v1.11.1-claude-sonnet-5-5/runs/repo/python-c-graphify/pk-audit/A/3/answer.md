I found no public-key cryptography in this repository's Python source, so there is nothing to flag and nothing to change.

- **What I searched for:** I searched all `.py` files for key exchange, signatures, certificates, TLS/SSH and public-key libraries. I looked for `cryptography`, `Crypto`, `OpenSSL`, `nacl`, `paramiko`, `jwt`, `ssl`, `load_pem`, `generate_private_key` and `create_default_context`. None of them are imported or called.
- **What I did find:** The only cryptographic calls are `hashlib` hashes: SHA-1, SHA-256, MD5 and BLAKE2b. They are used for cache keys, IDs, change detection and fingerprints, in files such as `cache.py`, `detect.py`, `ids.py`, `extract.py` and `llm.py`. Hashes aren't key exchange, signatures or certificates, and they aren't public-key algorithms, so I left them out of the claims.
- **Other matches:** Hits like `id_rsa` in `detect.py` are regex patterns that skip private-key files. They are strings, not cryptographic calls.
- **Limits:** My second search was narrow and I did not read every file. I can't rule out a use that my patterns missed.

**Plan (nothing changed so far):**
1. Record "no public-key algorithms in use" as the baseline for the migration.
2. Add a check to CI that fails if any `cryptography`, `Crypto`, `ssl`, `paramiko` or `jwt` import appears, so a new public-key use is flagged for review.
3. Optionally tidy the hashes. SHA-1 and MD5 are not post-quantum concerns, since they aren't public-key. Some SHA-1 calls, such as in `export.py` and `extractors/engine.py`, lack `usedforsecurity=False`, so adding it would make their intent clear.

```json
{"claims": []}
```