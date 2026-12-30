I found no public-key cryptography in this repository, so nothing in it is vulnerable to a quantum computer.

I checked two ways. The scanner inventory has 58 findings, all in the project's own `.py` files. They are:
- SHA-1, SHA-256, MD5 and BLAKE2b hashes.
- One `os.urandom` call.
- One RC4 call in a test.

None of these is public-key cryptography. I also searched the `.py` files for RSA, ECDSA, Ed25519, DH and ECDH. The same search covered `cryptography`, PyCryptodome, PyNaCl, paramiko, `ssl` and `jwt` imports. The only hits were these three strings, none of which is a cryptographic call:
- `graphify/detect.py:145` is a comment about `id_rsa` filenames.
- `tests/test_detect.py:4407` is a filename in a list of secret-file names.
- `tests/test_security.py:567` is an RSA PEM header inside a test string.

**Not quantum-vulnerable, but weak and worth cleaning up:**
- **MD5 and SHA-1:** both are used for IDs, cache keys and salts. Most calls set `usedforsecurity=False` or are marked `# nosec`.
- **HTTP Digest auth:** `worked/httpx/raw/auth.py` lines 85 and 89–91 use MD5. That is the Digest auth scheme and is not public-key cryptography.
- **RC4 test call:** `tests/test_pdf_extra_warning.py:73` calls pypdf's RC4-128 encryption. It sits in a test and the scanner marks it unreachable.

The repository is ready as far as public-key cryptography goes. It has nothing to migrate to post-quantum algorithms. The limit of this check is that it only covers the project's Python source. It doesn't cover what dependencies or the operating system do, such as TLS in HTTP clients.

```json
{"claims": []}
```