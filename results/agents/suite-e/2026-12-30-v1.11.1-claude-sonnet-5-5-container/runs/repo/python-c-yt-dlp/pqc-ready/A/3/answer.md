This repository is not ready for post-quantum cryptography. I found these quantum-vulnerable uses:

- **RSA key generation and decryption:** `yt_dlp/extractor/wrestleuniverse.py` generates a 2048-bit RSA key at line 129. It decrypts with RSA-OAEP at line 130 and exports the public key at line 140.
- **RSA-PKCS1 v1.5 encryption:** `yt_dlp/extractor/bilibili.py` imports a public key at line 2241 and encrypts the password with it at line 2242.
- **Raw RSA encryption:** `yt_dlp/extractor/adn.py` runs a hand-written RSA operation at line 211. `yt_dlp/utils/_utils.py` has a similar helper, `ohdave_rsa_encrypt`, at line 4437. I found no caller of that helper.
- **TLS:** the client context in `yt_dlp/networking/_helper.py` is created at line 110. Its cipher list at line 141 offers ECDHE and DHE key exchange, and certificates are loaded at line 146. Wrapping the socket happens in `_urllib.py` at line 188. The test servers and clients also open TLS contexts. TLS key exchange and certificate signatures are quantum-vulnerable unless the underlying OpenSSL negotiates a hybrid post-quantum group, and nothing in the code shows that.

I found no post-quantum algorithms (ML-KEM, ML-DSA and similar). I searched for RSA, EC, DH, DSA, Ed25519, X25519, SSL, SSH and x509 names in `.py` files, so a use under another name could have been missed.

```json
{"claims": [
{"component":"","file":"yt_dlp/extractor/wrestleuniverse.py","lines":[129,129],"algorithm":"RSA","what":"key-generation","verdict":""},
{"component":"","file":"yt_dlp/extractor/wrestleuniverse.py","lines":[130,130],"algorithm":"RSA","what":"public-key-encryption","verdict":""},
{"component":"","file":"yt_dlp/extractor/wrestleuniverse.py","lines":[140,140],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"yt_dlp/extractor/bilibili.py","lines":[2241,2241],"algorithm":"RSA","what":"key","verdict":""},
{"component":"","file":"yt_dlp/extractor/bilibili.py","lines":[2242,2242],"algorithm":"RSA","what":"public-key-encryption","verdict":""},
{"component":"","file":"yt_dlp/extractor/adn.py","lines":[211,211],"algorithm":"RSA","what":"public-key-encryption","verdict":""},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[4437,4437],"algorithm":"RSA","what":"public-key-encryption","verdict":""},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[110,110],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"yt_dlp/networking/_urllib.py","lines":[188,188],"algorithm":"unknown","what":"protocol","verdict":""},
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