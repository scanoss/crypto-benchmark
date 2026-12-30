No. This repository is not ready for post-quantum cryptography. I found quantum-vulnerable public-key uses in these places:

- **RSA encryption, in several extractors:**
  - `bilibili.py` imports an RSA public key and encrypts the password with PKCS#1 v1.5.
  - `wrestleuniverse.py` generates a 2048-bit RSA key and uses it for OAEP decryption.
  - `adn.py` does raw RSA (`pow(m, e, n)`) with a hard-coded public key.
  - `_utils.py` has `ohdave_rsa_encrypt`, a raw RSA function. I found no caller of it in `yt_dlp`.
- **SRP in `goplay.py`:** it uses finite-field modular exponentiation, a Diffie-Hellman-style exchange that Shor's algorithm breaks.
- **TLS:** `yt_dlp/networking/_helper.py` builds the TLS client context, and its cipher string allows ECDH and DHE key exchange. It can also load a client certificate. The project doesn't choose the algorithms itself, so the algorithm is "unknown" for TLS. The test files also open TLS server contexts, listed below.

I found no post-quantum algorithms. I couldn't run shell commands in this session. I read only the key snippets and didn't open every call site, such as the `goplay.py` SRP code and the TLS test files.

```json
{"claims": [
{"component":"","file":"yt_dlp/extractor/bilibili.py","lines":[2241,2241],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"yt_dlp/extractor/bilibili.py","lines":[2242,2242],"algorithm":"RSA","what":"public-key-encryption","verdict":""},
{"component":"","file":"yt_dlp/extractor/wrestleuniverse.py","lines":[129,129],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"yt_dlp/extractor/wrestleuniverse.py","lines":[130,130],"algorithm":"RSA","what":"public-key-encryption","verdict":""},
{"component":"","file":"yt_dlp/extractor/adn.py","lines":[211,211],"algorithm":"RSA","what":"public-key-encryption","verdict":""},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[4437,4437],"algorithm":"RSA","what":"public-key-encryption","verdict":""},
{"component":"","file":"yt_dlp/extractor/goplay.py","lines":[322,322],"algorithm":"DH","what":"key-exchange","verdict":""},
{"component":"","file":"yt_dlp/extractor/goplay.py","lines":[324,324],"algorithm":"DH","what":"key-exchange","verdict":""},
{"component":"","file":"yt_dlp/extractor/goplay.py","lines":[372,372],"algorithm":"DH","what":"key-exchange","verdict":""},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[110,110],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[146,148],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[135,136],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[186,187],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[310,311],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[795,798],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[97,98],"algorithm":"unknown","what":"protocol","verdict":""}
]}
```