Yes, there are quantum-vulnerable uses, so the repository is not ready for post-quantum cryptography. I found uses in four places. This is yt-dlp. I counted a use only where a call performs the operation. I did not report imports, constants or comments.

**RSA**
- `yt_dlp/extractor/adn.py:211`: textbook RSA encryption with a hardcoded public key, done as `pow(m, e, n)`.
- `yt_dlp/extractor/bilibili.py:2241-2242`: it parses an RSA public key from the server and encrypts the password with PKCS#1 v1.5.
- `yt_dlp/extractor/wrestleuniverse.py:129`: generates a 2048-bit RSA key.
- `yt_dlp/extractor/wrestleuniverse.py:130`: builds an RSA-OAEP cipher from that key.
- `yt_dlp/extractor/wrestleuniverse.py:136`: decrypts API data with it.
- `yt_dlp/extractor/wrestleuniverse.py:140`: exports the public key in DER form.

**Finite-field Diffie-Hellman (SRP)**
- `yt_dlp/extractor/goplay.py:322-324`: modular exponentiation with the shared secret.
- `yt_dlp/extractor/goplay.py:372`: computes the client public value A = g^a mod N.

**TLS**
- `yt_dlp/networking/_helper.py:110`: opens a client TLS context. The key exchange and certificate signatures are negotiated by OpenSSL and are not fixed by this call.
- `yt_dlp/networking/_urllib.py:188`: wraps a socket in TLS.
- The test files also create TLS server contexts and wrap sockets, in `test/test_networking.py`, `test/test_http_proxy.py` and `test/test_websockets.py`. I did not list those individually.

No ECDSA, Ed25519, X25519 or SSH use turned up in my searches. The hashes, HMAC and AES in the code are not public-key cryptography and are not listed.

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [211, 211], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2241], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2242, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [136, 136], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [140, 140], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [322, 324], "algorithm": "DH", "what": "key-exchange", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [372, 372], "algorithm": "DH", "what": "key-exchange", "verdict": ""},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "yt_dlp/networking/_urllib.py", "lines": [188, 188], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```