I found no public-key cryptography in this repository, so there is nothing to flag. The inventory has 58 findings, and none of them is a key exchange, signature, certificate, key generation or TLS/SSH use. I also grepped the `.py` files for RSA, ECDSA, Ed25519, X25519, ECDH, DSA, X.509, `ssl`, paramiko, nacl and JWT. The only hits were the word "JWT" in test strings and an RSA PEM header inside a test string (`tests/test_security.py:567`). The header is test text, not a call, so it isn't a use. I did not open the source files themselves, so this rests on the inventory and that grep.

**What the inventory does contain** (hashes, one cipher, one random-bytes call):
- **SHA-256 (25 findings):** cache keys, file fingerprints and IDs. Examples are `graphify/cache.py`, `export.py` and `google_workspace.py`, plus tests.
- **SHA-1 (22):** node-ID salts and short digests, mostly in `graphify/extractors/*` and `ids.py`. Most calls pass `usedforsecurity=False`.
- **MD5 (8):** `watch.py` and `detect.py` use it for change detection. `worked/httpx/raw/auth.py` uses it for HTTP Digest authentication, which the protocol requires.
- **BLAKE2b (1):** an edge fingerprint in `extract.py:12328`.
- **RC4-128 (1):** `tests/test_pdf_extra_warning.py:73`, a pypdf test call that is unreachable.
- **`os.urandom` (1):** `tests/test_office_limits.py:77`, filler data in a test.

None of these is a public-key algorithm, so the flag rule (anything other than P-384, RSA-3072, ML-KEM or ML-DSA) catches nothing. I made no claims, because every claim needs a verdict of "flagged" or "allowed" and those apply only to public-key uses.

**Plan** (nothing has been changed):
1. No post-quantum migration work is needed for public-key cryptography. It would only be needed if key exchange, signatures or certificates are added later.
2. Optional hygiene for the quantum-safe goal: add `usedforsecurity=False` to the SHA-1 and MD5 calls that lack it (for example `export.py:668`, `extractors/resolution.py:1129` and `1312`). The other SHA-1 and MD5 calls already pass it.
3. Leave the HTTP Digest MD5 in `worked/httpx/raw/auth.py` alone, since the protocol mandates it. It is also sample code that nothing calls.
4. Add a CI check that fails if a public-key library is imported or called. Its allowlist would be P-384, RSA-3072, ML-KEM and ML-DSA.

```json
{"claims": []}
```