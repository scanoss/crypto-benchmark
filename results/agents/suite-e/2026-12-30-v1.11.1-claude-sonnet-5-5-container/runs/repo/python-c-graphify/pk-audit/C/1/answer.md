**Result: this repository has no public-key cryptography.** I found no key exchange, signatures or certificates, so no public-key algorithm needs flagging.

**How I checked**
- The scanner inventory has 58 findings, all in the project's own Python code. All 58 are hashes, plus one CSPRNG call and one RC4 call. None is RSA, ECDSA, Ed25519, X25519, ECDH, DH, DSA, a certificate, or a TLS or SSH context.
- I searched all `.py` files for imports of `cryptography`, `Crypto`, `nacl`, `paramiko`, `jwt`, `OpenSSL`, `ssl`, `rsa`, `ecdsa` and `oqs`. There were none.
- The only crypto-related import is `hmac` in `graphify/serve.py:3565`. It is used only for `hmac.compare_digest` at line 3574. That is a constant-time string comparison, not a MAC computation, so I did not count it as a use.

**What the code does use**
- Symmetric primitives are SHA-256, SHA-1, MD5 and BLAKE2b.
- Almost all of them are used for cache keys, IDs, salts and file fingerprints.
- The one other use is HTTP Digest auth in `worked/httpx/raw/auth.py`. That file is sample code, but it is project-owned and not vendored.
- SHA-1 and MD5 are weak by today's standards. They are not public-key algorithms and not exposed to quantum attacks the way RSA and ECC are, so I did not flag them.
- Some `hashlib` calls pass `usedforsecurity=False` and none protects a secret.
- `tests/test_pdf_extra_warning.py:73` encrypts a PDF with RC4-128 through pypdf, and it is a test. RC4 is a weak symmetric cipher and not a public-key algorithm, so I did not flag it.
- `tests/test_office_limits.py:77` calls `os.urandom` to generate random test data.

**Plan (nothing has been changed)**
1. For the post-quantum migration, no work is needed. There is nothing to replace with ML-KEM or ML-DSA, and no P-384 or RSA-3072 key sizes to check.
2. Optionally, a separate hygiene task could replace MD5 and SHA-1 with SHA-256 where the value is not a pure internal identifier. The best candidate is the Digest auth sample, though that protocol requires MD5.
3. Add a CI check that fails if a public-key library is imported. It would also catch any future public-key use.

Every use in the inventory is a hash, a CSPRNG call or RC4, and none is a key exchange, signature or certificate use. Because the verdict only applies to public-key algorithms, I'm reporting no claims.

```json
{"claims": []}
```