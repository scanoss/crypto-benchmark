No, this repository is not ready for post-quantum cryptography. yt-dlp uses RSA, finite-field SRP (a Diffie-Hellman-style exchange) and TLS, and a quantum computer breaks all three. I found these uses by searching the `.py` files. I did not open every hit in full, so a few line ranges are taken from the search results.

**RSA**
- `yt_dlp/extractor/wrestleuniverse.py:129` generates a 2048-bit RSA key.
- `yt_dlp/extractor/wrestleuniverse.py:130` creates an RSA-OAEP cipher, and line 136 decrypts with it.
- `yt_dlp/extractor/wrestleuniverse.py:140` exports the public key.
- `yt_dlp/extractor/bilibili.py:2241` imports an RSA public key.
- `yt_dlp/extractor/bilibili.py:2242` encrypts the password with RSA PKCS#1 v1.5.
- `yt_dlp/extractor/adn.py:209-211` does a raw RSA public-key operation (`pow(m, e, n)`) with a hard-coded key.
- `yt_dlp/utils/_utils.py:4437` is a generic RSA helper that does the same `pow(payload, exponent, modulus)`.

**Finite-field Diffie-Hellman (SRP)**
- `yt_dlp/extractor/goplay.py:372` computes the client public value `pow(g, a, N)`.
- `yt_dlp/extractor/goplay.py:322-324` does the SRP modular exponentiations.

**TLS (certificate-based key exchange and signatures)**
- `yt_dlp/networking/_helper.py:110` creates the client `SSLContext`.
- `yt_dlp/networking/_helper.py:146` loads a client certificate chain.
- `yt_dlp/networking/_urllib.py:188` wraps the socket in TLS.
- The test servers in `test/test_networking.py`, `test/test_http_proxy.py` and `test/test_websockets.py` create TLS server contexts and load certificates. I list the main ones below.

I found no post-quantum algorithms. Symmetric AES and the hashes are not broken by Shor's algorithm, so I left them out.

```json
{"claims": [
{"component":"","file":"yt_dlp/extractor/wrestleuniverse.py","lines":[129,129],"algorithm":"RSA","what":"key-generation","verdict":"quantum-vulnerable"},
{"component":"","file":"yt_dlp/extractor/wrestleuniverse.py","lines":[130,130],"algorithm":"RSA","what":"public-key-encryption","verdict":"quantum-vulnerable"},
{"component":"","file":"yt_dlp/extractor/wrestleuniverse.py","lines":[140,140],"algorithm":"RSA","what":"key","verdict":"quantum-vulnerable"},
{"component":"","file":"yt_dlp/extractor/bilibili.py","lines":[2241,2241],"algorithm":"RSA","what":"key","verdict":"quantum-vulnerable"},
{"component":"","file":"yt_dlp/extractor/bilibili.py","lines":[2242,2242],"algorithm":"RSA","what":"public-key-encryption","verdict":"quantum-vulnerable"},
{"component":"","file":"yt_dlp/extractor/adn.py","lines":[209,211],"algorithm":"RSA","what":"public-key-encryption","verdict":"quantum-vulnerable"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[4437,4437],"algorithm":"RSA","what":"public-key-encryption","verdict":"quantum-vulnerable"},
{"component":"","file":"yt_dlp/extractor/goplay.py","lines":[372,372],"algorithm":"DH","what":"key-exchange","verdict":"quantum-vulnerable"},
{"component":"","file":"yt_dlp/extractor/goplay.py","lines":[322,324],"algorithm":"DH","what":"key-exchange","verdict":"quantum-vulnerable"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[110,110],"algorithm":"unknown","what":"protocol","verdict":"quantum-vulnerable"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[146,146],"algorithm":"unknown","what":"certificate","verdict":"quantum-vulnerable"},
{"component":"","file":"yt_dlp/networking/_urllib.py","lines":[188,188],"algorithm":"unknown","what":"protocol","verdict":"quantum-vulnerable"},
{"component":"","file":"test/test_networking.py","lines":[310,312],"algorithm":"unknown","what":"protocol","verdict":"quantum-vulnerable"},
{"component":"","file":"test/test_networking.py","lines":[795,799],"algorithm":"unknown","what":"protocol","verdict":"quantum-vulnerable"},
{"component":"","file":"test/test_http_proxy.py","lines":[135,140],"algorithm":"unknown","what":"protocol","verdict":"quantum-vulnerable"},
{"component":"","file":"test/test_http_proxy.py","lines":[186,188],"algorithm":"unknown","what":"protocol","verdict":"quantum-vulnerable"},
{"component":"","file":"test/test_websockets.py","lines":[97,98],"algorithm":"unknown","what":"protocol","verdict":"quantum-vulnerable"},
{"component":"","file":"test/test_websockets.py","lines":[109,112],"algorithm":"unknown","what":"protocol","verdict":"quantum-vulnerable"}
]}
```