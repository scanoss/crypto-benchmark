**No, the repository is not ready for post-quantum cryptography.** It uses RSA in three extractors and TLS through Python's `ssl` module. A quantum computer breaks both. The inventory scanner lists no public-key algorithms at all, so I found these by searching the source and reading the call sites.

**RSA (broken by Shor's algorithm)**
- `yt_dlp/extractor/adn.py` line 211 does a raw RSA public-key encryption with `pow(m, e, n)`. It uses a hard-coded 1024-bit key, and the PKCS#1 padding comes from `pkcs1pad` at line 209.
- `yt_dlp/extractor/bilibili.py` lines 2241–2242 import an RSA public key from the server and encrypt the password with PKCS#1 v1.5.
- `yt_dlp/extractor/wrestleuniverse.py`:
  - Line 129 generates a 2048-bit RSA key.
  - Line 130 creates an RSA-OAEP cipher (with SHA-1) that is later used to decrypt API responses.
- `yt_dlp/utils/_utils.py` line 4437 is `ohdave_rsa_encrypt`, a textbook RSA helper. It is only called from tests, so the scanner marks it unreachable.

**TLS / certificates (key exchange and signatures are not post-quantum)**
- `yt_dlp/networking/_helper.py` line 110 creates the client TLS context. Lines 141–142 restrict its ciphers to ECDH/DHE suites with TLS 1.2 as the minimum version. Lines 146–148 load a client certificate and key.
- The test servers in `test/test_websockets.py`, `test/test_networking.py` and `test/test_http_proxy.py` also create TLS contexts and load certificates. I did not list these as claims. I read only the `load_cert_chain` calls as the certificate-loading uses.

The other cryptography in the repository is symmetric or hashing: AES, MD5, SHA-1, SHA-256 and HMAC. DPAPI is used for cookie decryption. These are not broken by Shor's algorithm. Grover's algorithm weakens them only modestly. I did not check key sizes or contexts for those.

The repository has no post-quantum algorithms. TLS depends on whatever the system OpenSSL supports.

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [211, 211], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "quantum-vulnerable"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2241], "algorithm": "RSA", "what": "key", "verdict": "quantum-vulnerable"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2242, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "quantum-vulnerable"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": "quantum-vulnerable"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "quantum-vulnerable"},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [4437, 4437], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "quantum-vulnerable"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": "quantum-vulnerable"},
{"component": "", "file": "test/test_websockets.py", "lines": [98, 98], "algorithm": "unknown", "what": "certificate", "verdict": "quantum-vulnerable"},
{"component": "", "file": "test/test_websockets.py", "lines": [112, 112], "algorithm": "unknown", "what": "certificate", "verdict": "quantum-vulnerable"},
{"component": "", "file": "test/test_websockets.py", "lines": [122, 122], "algorithm": "unknown", "what": "certificate", "verdict": "quantum-vulnerable"},
{"component": "", "file": "test/test_networking.py", "lines": [311, 311], "algorithm": "unknown", "what": "certificate", "verdict": "quantum-vulnerable"},
{"component": "", "file": "test/test_networking.py", "lines": [359, 359], "algorithm": "unknown", "what": "certificate", "verdict": "quantum-vulnerable"},
{"component": "", "file": "test/test_networking.py", "lines": [384, 384], "algorithm": "unknown", "what": "certificate", "verdict": "quantum-vulnerable"},
{"component": "", "file": "test/test_networking.py", "lines": [798, 798], "algorithm": "unknown", "what": "certificate", "verdict": "quantum-vulnerable"},
{"component": "", "file": "test/test_http_proxy.py", "lines": [136, 136], "algorithm": "unknown", "what": "certificate", "verdict": "quantum-vulnerable"},
{"component": "", "file": "test/test_http_proxy.py", "lines": [187, 187], "algorithm": "unknown", "what": "certificate", "verdict": "quantum-vulnerable"}
]}
```