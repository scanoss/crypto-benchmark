**No, the repository is not ready for post-quantum cryptography.** I found RSA and TLS uses that a quantum computer breaks. Nothing in the project uses a post-quantum algorithm. Some of these uses are in test code and a few are small helpers. I did not run anything: the shell was denied, so every finding comes from searching and reading files.

**RSA (broken by Shor's algorithm):**
- `yt_dlp/extractor/adn.py:211` does textbook RSA encryption with a hard-coded public key, using `pow(m, e, n)`.
- `yt_dlp/utils/_utils.py:4437` is the `ohdave_rsa_encrypt` helper, which also does RSA with `pow`. Its only caller is a test, at `test/test_utils.py:1782`.
- `yt_dlp/extractor/bilibili.py:2241` imports an RSA public key.
- `yt_dlp/extractor/bilibili.py:2242` encrypts the password with RSA PKCS#1 v1.5.
- `yt_dlp/extractor/wrestleuniverse.py:129` generates a 2048-bit RSA key.
- `yt_dlp/extractor/wrestleuniverse.py:130` creates an RSA-OAEP cipher from that key.
- `yt_dlp/extractor/wrestleuniverse.py:136` decrypts with that cipher.

**TLS (certificates and key exchange are classical, so they are quantum-vulnerable):**
- `yt_dlp/networking/_helper.py:110` opens the client TLS context.
- `yt_dlp/networking/_helper.py:140-141` restricts the cipher list to ECDH and DHE key exchange.
- `yt_dlp/networking/_helper.py:146-148` loads a client certificate chain.
- `yt_dlp/networking/_urllib.py:188` wraps the socket in TLS.
- The test servers and clients in `test/test_networking.py`, `test/test_http_proxy.py`, `test/test_websockets.py` and `test/test_networking_utils.py` also open TLS contexts. I listed the server contexts that load a certificate, plus the client context at `test/test_networking_utils.py:92`, and left out the rest of that file.

I did not list the bare `ssl.SSLContext(...)` call at `test/test_networking.py:338` or the one at `test/test_websockets.py:154`. Neither loads a certificate.

AES and SHA-1 are present but are not public-key cryptography, so I left them out of the list.

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [211, 211], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [4437, 4437], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "test/test_utils.py", "lines": [1782, 1782], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2241], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2242, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [136, 136], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [140, 141], "algorithm": "ECDH", "what": "key-exchange", "verdict": ""},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "yt_dlp/networking/_urllib.py", "lines": [188, 188], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking.py", "lines": [310, 312], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking.py", "lines": [356, 360], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking.py", "lines": [381, 385], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking.py", "lines": [795, 799], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_http_proxy.py", "lines": [135, 140], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_http_proxy.py", "lines": [186, 188], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_websockets.py", "lines": [97, 98], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_websockets.py", "lines": [109, 112], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_websockets.py", "lines": [119, 122], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking_utils.py", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```