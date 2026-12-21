I found no key exchange, signatures, certificates or any other public-key cryptography in this project's Python source, so nothing is flagged and nothing is allowed. The scanner inventory has 57 findings, and all of them are hashes or a random-number call. A search for imports of `cryptography`, `Crypto`, `nacl`, `paramiko`, `ssl`, `jwt`, `oqs`, `OpenSSL`, `ecdsa` and `rsa` found none. I did not run a broader text search, because it only returned unrelated word matches.

**What the inventory shows**
- **Hashes:** SHA-1 (22 uses), SHA-256 (25), MD5 (8) and BLAKE2b (1).
- **Purpose:** they build cache keys, node IDs, filename suffixes and change-detection digests. None signs, verifies or authenticates anything.
- **Random numbers:** one `os.urandom` call, in a test.
- **Digest authentication (`worked/httpx/raw/auth.py`):** MD5 builds the client nonce and the digest-authentication response, as the HTTP digest protocol specifies. These are not public-key uses, and this file is a sample under `worked/` that the scanner marks unreachable.
- **Post-quantum relevance:** hashes are not public-key algorithms, so they don't fall under your flag rule. SHA-1 and MD5 are weak hashes and worth replacing with SHA-256 in any case, but that is a separate hygiene task.

**Plan (nothing has been changed)**
1. Make no migration changes, because there is no public-key code to move to P-384, RSA-3072, ML-KEM or ML-DSA.
2. Optionally replace SHA-1 and MD5 with SHA-256 in the reachable code paths. Changing them will invalidate existing caches and change generated IDs, so it needs a compatibility decision first.
3. Add a CI check that fails if a public-key library import appears, so a future non-compliant algorithm is caught.
4. Re-run the audit if dependencies or other languages are brought into scope. This audit covered only the project's own `.py` files.

No claims are listed because no public-key uses were found.

```json
{"claims": []}
```