I found no key exchange, signature or certificate code in this repository's Python source, so there are no public-key algorithms to flag.

The scanner reported 58 findings, all in the project's own code and none in dependencies. They are hashes (SHA-1, SHA-256, MD5, BLAKE2b), one `os.urandom` call, and one RC4 call. I also searched the `.py` files for RSA, ECDSA, Ed25519, X25519, DSA, ECDH, x509, `ssl`, `cryptography.hazmat`, PyCryptodome and paramiko. The three hits are not crypto operations:
- `graphify/extractors/resolution.py` line 3156 lists `"ssl"` among Python standard-library module names.
- `tests/test_languages.py` line 5212 asserts on a label string `"ssl-server"`.
- `tests/test_security.py` line 567 builds a fake `BEGIN RSA PRIVATE KEY` text block as test input. It performs no operation, so I did not count it.

The claims below follow the format you asked for, but they cover only hash and cipher findings, which fall outside the public-key question. Every claim therefore carries the verdict "allowed" (no public-key algorithm in it to flag). These weak or legacy primitives are worth a later review, but they are not public-key and not quantum-vulnerable in the same way.

**Plan (nothing has been changed):**
1. No public-key migration is needed, because the code has no key exchange, signature or certificate use.
2. Optionally replace MD5 and SHA-1 with SHA-256 where they identify content or build IDs. The ones to replace are the digest-auth uses in `worked/httpx/raw/auth.py`, which are protocol-bound, and `graphify/detect.py` and `graphify/watch.py`. Most call sites already pass `usedforsecurity=False`. Changing the IDs would change cache keys and node IDs, so check that impact first.
3. The RC4 call is in a test (`tests/test_pdf_extra_warning.py`). It could switch to AES if the test allows.
4. Add a CI check that fails if RSA, ECC or DH imports appear without an approved algorithm.

```json
{"claims": [
{"component":"","file":"tests/test_pdf_extra_warning.py","lines":[73,73],"algorithm":"RC4","what":"other","verdict":"allowed"},
{"component":"","file":"worked/httpx/raw/auth.py","lines":[89,89],"algorithm":"MD5","what":"hash","verdict":"allowed"},
{"component":"","file":"graphify/detect.py","lines":[2469,2469],"algorithm":"MD5","what":"hash","verdict":"allowed"},
{"component":"","file":"graphify/watch.py","lines":[1986,1988],"algorithm":"MD5","what":"hash","verdict":"allowed"},
{"component":"","file":"graphify/watch.py","lines":[2012,2012],"algorithm":"MD5","what":"hash","verdict":"allowed"}
]}
```