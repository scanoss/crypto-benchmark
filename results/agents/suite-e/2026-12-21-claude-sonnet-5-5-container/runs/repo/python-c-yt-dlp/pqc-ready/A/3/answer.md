No, this repository (yt-dlp) is not ready for post-quantum cryptography. It uses RSA, finite-field Diffie-Hellman (inside an SRP login) and certificate-based TLS. A quantum computer breaks all of these. I found no post-quantum algorithms in the code I searched.

Uses in the project's code:
- **RSA-OAEP key generation and decryption:** `wrestleuniverse.py` generates a 2048-bit RSA key (line 129) and decrypts with RSA-OAEP (line 130). It also exports the public key (line 140).
- **RSA encryption of a password:** `bilibili.py` imports an RSA public key and encrypts with PKCS#1 v1.5 (lines 2241–2242).
- **Hand-written RSA:** `adn.py` line 211 does a raw RSA `pow` on padded data. `utils/_utils.py` line 4437 does the same in `ohdave_rsa_encrypt`.
- **Diffie-Hellman in SRP:** `goplay.py` computes SRP values with modular exponentiation (lines 322–324 and 372). SRP is a finite-field Diffie-Hellman-style exchange.
- **TLS in the networking layer:** `networking/_helper.py` line 110 creates the client TLS context. The key exchange and certificate checks come from the system's ssl library, which in practice uses ECDH and RSA or ECDSA certificates. Line 141 sets an ECDH/DHE cipher string.
- **TLS in the tests:** Test servers create TLS server contexts with certificate chains. They are in `test_http_proxy.py`, `test_networking.py` and `test_websockets.py`.

I listed each TLS context creation as one use. I did not list the separate `wrap_socket` and `load_cert_chain` calls, and I did not list the networking code that only uses a context built elsewhere. I did not read the contents of `testcert.pem`.

```json
{"claims": [
{"component":"","file":"yt_dlp/extractor/wrestleuniverse.py","lines":[129,129],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"yt_dlp/extractor/wrestleuniverse.py","lines":[130,130],"algorithm":"RSA","what":"public-key-encryption","verdict":""},
{"component":"","file":"yt_dlp/extractor/wrestleuniverse.py","lines":[140,140],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"yt_dlp/extractor/bilibili.py","lines":[2241,2241],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"yt_dlp/extractor/bilibili.py","lines":[2242,2242],"algorithm":"RSA","what":"public-key-encryption","verdict":""},
{"component":"","file":"yt_dlp/extractor/adn.py","lines":[211,211],"algorithm":"RSA","what":"public-key-encryption","verdict":""},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[4437,4437],"algorithm":"RSA","what":"public-key-encryption","verdict":""},
{"component":"","file":"yt_dlp/extractor/goplay.py","lines":[322,324],"algorithm":"DH","what":"key-exchange","verdict":""},
{"component":"","file":"yt_dlp/extractor/goplay.py","lines":[372,372],"algorithm":"DH","what":"key-exchange","verdict":""},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[110,110],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[135,136],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[186,187],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[310,312],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[338,339],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[356,360],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[381,385],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[795,799],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[97,98],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[109,112],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[119,122],"algorithm":"unknown","what":"protocol","verdict":""}
]}
```