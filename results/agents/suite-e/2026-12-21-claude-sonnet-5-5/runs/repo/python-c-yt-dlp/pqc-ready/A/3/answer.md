**The repository is not ready for post-quantum cryptography.** It has a few RSA uses and several TLS sessions, and all of them are quantum-breakable. I found no post-quantum algorithms anywhere. The RSA uses are small and well isolated. The TLS sessions get their algorithms from OpenSSL, so they depend on the OpenSSL build rather than on yt-dlp's own code.

**Own-code RSA uses:**
- `yt_dlp/extractor/bilibili.py:2241-2242` imports an RSA public key and encrypts the login password with PKCS#1 v1.5.
- `yt_dlp/extractor/wrestleuniverse.py:129` generates an RSA-2048 key pair.
- `yt_dlp/extractor/wrestleuniverse.py:130` creates the RSA-OAEP cipher with SHA-1 on that key.
- `yt_dlp/extractor/wrestleuniverse.py:136` decrypts with that cipher.
- `yt_dlp/extractor/adn.py:209-212` does raw textbook RSA with a hardcoded public key (`n`, `e = 65537`), using `pow()` after PKCS#1 padding.
- `yt_dlp/utils/_utils.py:4424` defines `ohdave_rsa_encrypt`, but nothing in `yt_dlp` calls it. Only the test at `test/test_utils.py:1782` does.

**TLS uses (key exchange and certificate authentication happen inside OpenSSL):**
- `yt_dlp/networking/_helper.py:110` creates the client TLS context.
- `yt_dlp/networking/_helper.py:140-141` restricts the ciphers to ECDH/DHE suites.
- `yt_dlp/networking/_helper.py:146` loads the client certificate.
- `yt_dlp/networking/_urllib.py:188` wraps a socket in TLS.
- The test servers open TLS sessions at `test/test_networking.py:312`, `test/test_networking.py:339`, `test/test_networking.py:360`, `test/test_networking.py:385` and `test/test_networking.py:799`. They also open them at `test/test_http_proxy.py:140` and `test/test_http_proxy.py:188`.

I searched for RSA, ECDSA, Ed25519, X25519, DH, certificate and TLS calls. I did not read every file that matched, so a use under a different name could be missing.

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2241], "algorithm": "RSA", "what": "key", "verdict": "quantum-vulnerable"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2242, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "quantum-vulnerable"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": "quantum-vulnerable"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "quantum-vulnerable"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [136, 136], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "quantum-vulnerable"},
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [209, 212], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "quantum-vulnerable"},
{"component": "", "file": "test/test_utils.py", "lines": [1782, 1782], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "quantum-vulnerable"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": "quantum-vulnerable"},
{"component": "", "file": "yt_dlp/networking/_urllib.py", "lines": [188, 188], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "test/test_networking.py", "lines": [310, 312], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "test/test_networking.py", "lines": [338, 339], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "test/test_networking.py", "lines": [356, 360], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "test/test_networking.py", "lines": [381, 385], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "test/test_networking.py", "lines": [795, 799], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "test/test_http_proxy.py", "lines": [135, 140], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "test/test_http_proxy.py", "lines": [186, 188], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"}
]}
```