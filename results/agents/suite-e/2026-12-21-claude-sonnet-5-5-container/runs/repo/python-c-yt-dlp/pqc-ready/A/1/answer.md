The repository is not ready for post-quantum cryptography. It is yt-dlp, and I found RSA, finite-field Diffie-Hellman (SRP) and TLS, all of which a quantum computer breaks. I found no post-quantum algorithms. I did not read every extractor in full. The list comes from searches for key, RSA, TLS-context and modular-exponentiation calls.

**RSA**
- `yt_dlp/extractor/wrestleuniverse.py:129` generates a 2048-bit RSA key.
- `yt_dlp/extractor/wrestleuniverse.py:130` sets up RSA-OAEP decryption with that key.
- `yt_dlp/extractor/wrestleuniverse.py:140` exports the public key.
- `yt_dlp/extractor/bilibili.py:2241` imports an RSA public key.
- `yt_dlp/extractor/bilibili.py:2242` encrypts the password with RSA PKCS#1 v1.5.
- `yt_dlp/extractor/adn.py:211` does raw RSA encryption with `pow` after PKCS#1 padding.
- `yt_dlp/utils/_utils.py:4437` is `ohdave_rsa_encrypt`, a raw RSA modular exponentiation.

**Finite-field Diffie-Hellman**
- `yt_dlp/extractor/goplay.py:322`, `:324` and `:372` use `pow` over a large prime modulus for the SRP exchange (AWS Cognito).

**TLS (certificate and key-exchange negotiation)**
- `yt_dlp/networking/_helper.py:110` creates the client TLS context.
- `yt_dlp/networking/_helper.py:146` loads a client certificate chain.
- `yt_dlp/networking/_urllib.py:188` wraps the socket in TLS.
- The cipher string at `yt_dlp/networking/_helper.py:141` names ECDH and DHE suites. It is configuration, so I did not count it as a use.
- Test servers also open TLS contexts and load certificates:
  - `test/test_networking.py:310`
  - `test/test_networking.py:338`
  - `test/test_networking.py:356`
  - `test/test_networking.py:381`
  - `test/test_networking.py:795`
  - `test/test_http_proxy.py:135`
  - `test/test_http_proxy.py:186`
  - `test/test_websockets.py:97`

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [140, 140], "algorithm": "RSA", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2241], "algorithm": "RSA", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2242, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [211, 211], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [4437, 4437], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [322, 324], "algorithm": "DH", "what": "key-exchange", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [372, 372], "algorithm": "DH", "what": "key-exchange", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 146], "algorithm": "unknown", "what": "certificate", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/networking/_urllib.py", "lines": [188, 188], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "test/test_networking.py", "lines": [310, 312], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "test/test_networking.py", "lines": [338, 339], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "test/test_networking.py", "lines": [356, 360], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "test/test_networking.py", "lines": [381, 385], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "test/test_networking.py", "lines": [795, 799], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "test/test_http_proxy.py", "lines": [135, 140], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "test/test_http_proxy.py", "lines": [186, 188], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "test/test_websockets.py", "lines": [97, 98], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"}
]}
```