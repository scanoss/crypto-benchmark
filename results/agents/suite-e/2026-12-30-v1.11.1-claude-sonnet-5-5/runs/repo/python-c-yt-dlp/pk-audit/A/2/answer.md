I found no use of P-384, ML-KEM or ML-DSA. Every public-key use I found is flagged. I changed no files. The Bash tool was denied, so I did not re-read the goplay, adn, bilibili and `_utils.py` call sites. I judged those from grep matches alone. I opened only `_helper.py` and `wrestleuniverse.py`. I also didn't walk the extractor tree line by line, so a use that none of my search patterns matched could be missing.

**Inventory**
- **RSA key generation (2048-bit):** `wrestleuniverse.py:129` generates a throwaway RSA-2048 key through PyCryptodome. It is below RSA-3072, so it is flagged.
- **RSA decryption (OAEP with SHA-1):** `wrestleuniverse.py:130` and `:136` decrypt API responses with that key. Flagged.
- **RSA encryption (PKCS#1 v1.5):** `bilibili.py:2241-2242` imports a server public key and encrypts the password hash with it. The key size comes from the server, so it can't be shown to be RSA-3072. Flagged.
- **RSA, raw modular exponentiation:** `adn.py:211` does textbook RSA with a hard-coded public key. `utils/_utils.py:4437` does the same in a helper. Neither fixes a key size at the call. Flagged.
- **Diffie-Hellman-style exchange:** `goplay.py` uses `pow(g, a, N)` at line 372 and again at lines 322-324. It looks like an SRP login (AWS Cognito-style) over a finite-field group, which is not P-384 or ML-KEM. Flagged.
- **TLS context:** `networking/_helper.py:110` builds the client context. The cipher string at lines 140-141 allows ECDH and DHE suites, so the call itself doesn't fix a curve or key size. Flagged.
- **Client certificate loading:** `networking/_helper.py:146` loads a client certificate. Its key type depends on the user's file, so it can't be shown to be P-384 or RSA-3072. Flagged.
- **Test TLS servers:** these call `load_cert_chain` with `testcert.pem` and the key type is unknown. They are in `test/test_http_proxy.py`, `test_networking.py` and `test_websockets.py`. I did not list them as claims.

Hashes, MACs and AES are not public-key uses, so I left them out. That covers MD5, SHA-1, SHA-256, HMAC, AES and CMAC.

**Plan, before any change**
1. Replace the RSA-2048 generation in `wrestleuniverse.py` with RSA-3072 or later. The server must accept it, so that needs checking first.
2. The RSA uses in `adn.py`, `bilibili.py` and `_utils.py`, and the SRP exchange in `goplay.py`, are fixed by third-party services. Document them as unchangeable by this project, or gate them behind an allowlist.
3. Pin the TLS cipher and group settings in `_helper.py` only once ML-KEM support is available in the Python `ssl` module.
4. Regenerate the test certificates as P-384 or RSA-3072 and re-run the networking tests.

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [136, 136], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2241], "algorithm": "RSA", "what": "key", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2242, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [211, 211], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [4437, 4437], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [372, 372], "algorithm": "DH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [322, 324], "algorithm": "DH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```