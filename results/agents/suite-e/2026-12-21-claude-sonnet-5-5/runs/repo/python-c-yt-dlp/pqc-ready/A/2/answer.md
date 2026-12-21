No. yt-dlp isn't ready for post-quantum cryptography. It has no post-quantum algorithms, and it uses several public-key schemes that a quantum computer breaks. I found these by searching the code and reading the relevant call sites. I did not read every line of every file.

**RSA**
- `yt_dlp/extractor/bilibili.py` 2241–2242: imports an RSA public key and encrypts the password with PKCS#1 v1.5.
- `yt_dlp/extractor/wrestleuniverse.py` 129: generates a 2048-bit RSA key.
- `yt_dlp/extractor/wrestleuniverse.py` 130: sets up RSA-OAEP decryption with that key.
- `yt_dlp/extractor/wrestleuniverse.py` 140: exports the public key.
- `yt_dlp/extractor/adn.py` 211: does textbook RSA encryption with `pow(m, e, n)`.
- `yt_dlp/utils/_utils.py` 4437: `ohdave_rsa_encrypt` does RSA with `pow`.

**Finite-field Diffie-Hellman**
- `yt_dlp/extractor/goplay.py` 322, 324, 372: the SRP login does modular exponentiation with `pow(g, x, N)`. Its security rests on the discrete-log problem. I did not read this file in full.

**TLS**
- `yt_dlp/networking/_helper.py` 110: creates the TLS client context.
- `yt_dlp/networking/_helper.py` 146: loads the client certificate. The cipher list at line 141 allows ECDHE and DHE key exchange.
- The test servers in `test/test_networking.py`, `test_websockets.py` and `test_http_proxy.py` also open TLS server contexts and load certificates. I list the context creation lines below.
- TLS key exchange and certificate signatures are quantum-vulnerable, and the project sets no post-quantum groups. Python's `ssl` module and OpenSSL make the actual algorithm choice, so the algorithm is "unknown" in the claims.

Other cryptography I saw is not public-key. That covers AES, Blowfish, CMAC and SHA-1 in `Cryptodome.py`. A quantum computer doesn't break those the same way, so I left them out. The `SHA1` passed to the OAEP call is only its padding hash.

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2241], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2242, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [140, 140], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [211, 211], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [4437, 4437], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [322, 322], "algorithm": "DH", "what": "key-exchange", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [324, 324], "algorithm": "DH", "what": "key-exchange", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [372, 372], "algorithm": "DH", "what": "key-exchange", "verdict": ""},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "test/test_networking.py", "lines": [310, 311], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking.py", "lines": [356, 359], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking.py", "lines": [381, 384], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking.py", "lines": [795, 798], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_websockets.py", "lines": [97, 98], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_websockets.py", "lines": [109, 112], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_websockets.py", "lines": [119, 122], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_http_proxy.py", "lines": [135, 136], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_http_proxy.py", "lines": [186, 187], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```