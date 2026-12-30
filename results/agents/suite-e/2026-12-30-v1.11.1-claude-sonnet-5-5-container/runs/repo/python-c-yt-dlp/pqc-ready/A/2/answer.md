No, this repository is not ready for post-quantum cryptography. It is yt-dlp, and it uses RSA, finite-field Diffie-Hellman (DH) and TLS in several places. A quantum computer breaks all of these public-key schemes. I did not find any post-quantum algorithms in the code.

Uses found:
- **`extractor/bilibili.py` 2241:** it imports an RSA public key.
- **`extractor/bilibili.py` 2242:** it encrypts the login password with RSA PKCS#1 v1.5.
- **`extractor/wrestleuniverse.py` 129:** it generates a 2048-bit RSA key.
- **`extractor/wrestleuniverse.py` 130:** it sets up RSA-OAEP decryption with that key.
- **`extractor/wrestleuniverse.py` 136:** it decrypts API responses with that key.
- **`extractor/wrestleuniverse.py` 139:** it exports the public key (the lines I read for this and the decrypt call were from `_call_encrypted_api`).
- **`extractor/adn.py` 211:** it does a raw RSA public-key operation with `pow` to build the authorization value.
- **`utils/_utils.py` 4437:** `ohdave_rsa_encrypt` does a raw RSA operation. Only a test calls it.
- **`extractor/goplay.py` 322, 324, 372:** the AWS Cognito SRP login does finite-field Diffie-Hellman-style exponentiation with `pow`.
- **`networking/_helper.py` 110:** it opens a TLS client context. The key exchange and certificate checks in TLS are quantum-vulnerable.

I did not list the TLS server contexts in the tests, so the list is not exhaustive.

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2241], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2242, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [211, 211], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [4437, 4437], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [372, 372], "algorithm": "DH", "what": "key-exchange", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [322, 322], "algorithm": "DH", "what": "key-exchange", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [324, 324], "algorithm": "DH", "what": "key-exchange", "verdict": ""},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```