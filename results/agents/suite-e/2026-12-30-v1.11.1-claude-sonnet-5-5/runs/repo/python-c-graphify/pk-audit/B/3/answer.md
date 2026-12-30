I found no key exchange, signatures or certificates in this project, so there is nothing to flag or allow. The inventory covers 58 findings in 34 Python files, all in the project's own code. They fall into three groups:

- **Hashes (56 findings):** SHA-256, SHA-1, MD5 and BLAKE2b, all through `hashlib`. They build cache keys, node IDs, file fingerprints and, in `worked/httpx/raw/auth.py`, an HTTP digest-auth response.
- **Symmetric cipher (1 finding):** RC4-128 in `tests/test_pdf_extra_warning.py:73`, a pypdf test that is unreachable from the application.
- **Random generator (1 finding):** `os.urandom` in `tests/test_office_limits.py`, used to produce test data.

There are no RSA, ECDSA, Ed25519, DH, ECDH or X.509 findings, and no TLS or SSH contexts. None of the three groups is a public-key algorithm, so the P-384 / RSA-3072 / ML-KEM / ML-DSA rule doesn't apply to any of them, and I made no claims.

The scanner only reports calls it can see. If this project uses public-key cryptography through some other route, it would not show up here. Examples are a dependency, a subprocess call to `openssl` or `ssh`, or a non-Python file.

**Plan (nothing has been changed):**
1. Make no post-quantum migration changes, because the project has no public-key use to migrate.
2. Optionally tidy the weak hashes, which are not a post-quantum concern:
   - MD5 digest auth in `worked/httpx/raw/auth.py` is protocol-mandated sample code.
   - The remaining SHA-1 and MD5 uses are non-security identifiers. Many already pass `usedforsecurity=False`, and the others could.
3. Re-run the inventory if TLS, JWT, signing or certificate features are added later.

```json
{"claims": []}
```