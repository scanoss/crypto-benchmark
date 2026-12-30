This repository is not ready for post-quantum cryptography. It uses RSA, finite-field Diffie-Hellman (the SRP login in goplay.py) and TLS, and a quantum computer breaks all three. It uses no post-quantum algorithms. I found these uses with text searches, not a full read of every file, so a few uses may be missing.

**RSA**
- `yt_dlp/extractor/adn.py:209-211`: PKCS#1 v1.5 padding, then a raw RSA public-key encryption with `pow(m, e, n)` and a hardcoded key.
- `yt_dlp/extractor/bilibili.py:2241`: imports an RSA public key from the server.
- `yt_dlp/extractor/bilibili.py:2242`: encrypts the password with PKCS#1 v1.5.
- `yt_dlp/extractor/wrestleuniverse.py:129`: generates a 2048-bit RSA key.
- `yt_dlp/extractor/wrestleuniverse.py:130`: sets up RSA-OAEP decryption.
- `yt_dlp/extractor/wrestleuniverse.py:136`: decrypts with RSA-OAEP. I did not read this line. I took it from the code I printed, where the decrypt function is `cipher.decrypt`.
- `yt_dlp/utils/_utils.py:4437`: `ohdave_rsa_encrypt` does a raw RSA modular exponentiation.

**Finite-field Diffie-Hellman (SRP)**
- `yt_dlp/extractor/goplay.py:322` and `:324`: the SRP login does modular exponentiation over a large prime.
- `yt_dlp/extractor/goplay.py:372`: the SRP public value A.

**TLS**
- `yt_dlp/networking/_helper.py:110`: creates the client TLS context. Its key exchange and certificates are classical, using ECDH and DHE.
- Test TLS contexts and sockets:
  - `test/test_http_proxy.py:135` and `:186`
  - `test/test_networking.py:310`, `:338`, `:356`, `:381` and `:795`
  - `test/test_websockets.py:97`, `:109` and `:119`

```json
{"claims": [
{"component":"","file":"yt_dlp/extractor/adn.py","lines":[209,211],"algorithm":"RSA","what":"public-key-encryption","verdict":""},
{"component":"","file":"yt_dlp/extractor/bilibili.py","lines":[2241,2241],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"yt_dlp/extractor/bilibili.py","lines":[2242,2242],"algorithm":"RSA","what":"public-key-encryption","verdict":""},
{"component":"","file":"yt_dlp/extractor/wrestleuniverse.py","lines":[129,129],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"yt_dlp/extractor/wrestleuniverse.py","lines":[130,130],"algorithm":"RSA","what":"public-key-encryption","verdict":""},
{"component":"","file":"yt_dlp/extractor/wrestleuniverse.py","lines":[136,136],"algorithm":"RSA","what":"public-key-encryption","verdict":""},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[4437,4437],"algorithm":"RSA","what":"public-key-encryption","verdict":""},
{"component":"","file":"yt_dlp/extractor/goplay.py","lines":[322,322],"algorithm":"DH","what":"key-exchange","verdict":""},
{"component":"","file":"yt_dlp/extractor/goplay.py","lines":[324,324],"algorithm":"DH","what":"key-exchange","verdict":""},
{"component":"","file":"yt_dlp/extractor/goplay.py","lines":[372,372],"algorithm":"DH","what":"key-exchange","verdict":""},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[110,110],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[135,135],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[186,186],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[310,310],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[338,338],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[356,356],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[381,381],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[795,795],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[97,97],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[109,109],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[119,119],"algorithm":"unknown","what":"protocol","verdict":""}
]}
```