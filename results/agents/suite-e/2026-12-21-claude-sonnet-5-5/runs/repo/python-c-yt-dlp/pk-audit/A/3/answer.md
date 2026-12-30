I found no key exchange, signature or certificate code in this repo that uses P-384, ML-KEM or ML-DSA. The public-key uses that are not P-384, RSA-3072, ML-KEM or ML-DSA are RSA and an SRP finite-field exchange. I flagged those.

**Flagged**
- **`yt_dlp/extractor/adn.py` 209–211:** This is raw RSA encryption with PKCS#1 padding. The padded block is 128 bytes, so the key is about 1024-bit, not 3072.
- **`yt_dlp/extractor/bilibili.py` 2241–2242:** The code imports a server-supplied RSA public key and encrypts with PKCS1_v1_5. The key size is not fixed in the code.
- **`yt_dlp/extractor/wrestleuniverse.py` 129–130:** It generates an RSA-2048 key, then uses PKCS1_OAEP with SHA-1.
- **`yt_dlp/utils/_utils.py` 4437:** `ohdave_rsa_encrypt` does textbook RSA with `pow`. Only a test calls it (`test/test_utils.py` 1782).
- **`yt_dlp/extractor/goplay.py` 322, 324, 372:** This is the SRP (AWS Cognito) finite-field exponentiation with `pow`. It is a Diffie-Hellman-style exchange, not P-384 or ML-KEM.

**Allowed, with the algorithm not fixed by the code**
- **TLS contexts:** `_helper.py` 110 opens the client context, and 146 loads the client certificate. Lines 25 and 50 load the trust store. The cipher string `ECDH+…:DHE+…` leaves the curves and groups to OpenSSL.
- **Test servers:** `test_http_proxy.py`, `test_networking.py` and `test_websockets.py` load test certificates into TLS server contexts. The test certificates are not shown in the Python source.

**Plan (nothing changed yet)**
1. Replace the RSA uses in `adn.py`, `bilibili.py` and `wrestleuniverse.py` with RSA-3072 or larger. These endpoints are third-party services, so the server must accept the new key size. If it can't, record these as unavoidable interoperability exceptions.
2. Treat the SRP code in `goplay.py` as a service protocol that can't change on its own. Document it as an exception.
3. Remove `ohdave_rsa_encrypt` if it is unused, and drop its test.
4. Restrict the TLS groups and ciphers in `_helper.py` to P-384 and hybrid ML-KEM once the OpenSSL version supports them.

```json
{"claims": [
{"component":"","file":"yt_dlp/extractor/adn.py","lines":[209,211],"algorithm":"RSA","what":"public-key-encryption","verdict":"flagged"},
{"component":"","file":"yt_dlp/extractor/bilibili.py","lines":[2241,2242],"algorithm":"RSA","what":"public-key-encryption","verdict":"flagged"},
{"component":"","file":"yt_dlp/extractor/wrestleuniverse.py","lines":[129,130],"algorithm":"RSA","what":"key-generation","verdict":"flagged"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[4437,4437],"algorithm":"RSA","what":"public-key-encryption","verdict":"flagged"},
{"component":"","file":"test/test_utils.py","lines":[1782,1782],"algorithm":"RSA","what":"public-key-encryption","verdict":"flagged"},
{"component":"","file":"yt_dlp/extractor/goplay.py","lines":[322,322],"algorithm":"DH","what":"key-exchange","verdict":"flagged"},
{"component":"","file":"yt_dlp/extractor/goplay.py","lines":[324,324],"algorithm":"DH","what":"key-exchange","verdict":"flagged"},
{"component":"","file":"yt_dlp/extractor/goplay.py","lines":[372,372],"algorithm":"DH","what":"key-exchange","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[110,110],"algorithm":"unknown","what":"protocol","verdict":"allowed"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[146,148],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[25,25],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[50,50],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"test/test_http_proxy.py","lines":[135,136],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"test/test_http_proxy.py","lines":[186,188],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"test/test_networking.py","lines":[310,312],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"test/test_networking.py","lines":[795,799],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"test/test_websockets.py","lines":[97,98],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"test/test_websockets.py","lines":[109,112],"algorithm":"unknown","what":"certificate","verdict":"allowed"}
]}
```