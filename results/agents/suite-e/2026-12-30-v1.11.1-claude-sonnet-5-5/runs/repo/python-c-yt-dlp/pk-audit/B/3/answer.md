I found no explicit key-exchange or signature calls in this project. The inventory has no RSA, ECDSA, ECDH, DH, Ed25519, ML-KEM or ML-DSA findings. All 143 findings are project code. The rest are symmetric or hash operations (AES, MD5, SHA-1, SHA-256, HMAC, PBKDF2), which are outside your public-key rule.

The public-key surface is Python `ssl` usage in yt-dlp's networking code and its tests:
- **Certificates:** 17 `load_cert_chain`, `load_verify_locations` and `load_default_certs` calls.
- **TLS contexts:** `ssl.SSLContext(...)` creations and `wrap_bio` in `test/test_http_proxy.py`, `test/test_websockets.py` and `yt_dlp/networking/_helper.py`.

Each of these calls takes its key and signature algorithm from a certificate file or from the system's OpenSSL defaults. The source never names an algorithm, so I recorded it as "unknown".

I can't show that these uses meet the P-384, RSA-3072, ML-KEM or ML-DSA allow-list, so I flagged all of them. A TLS 1.2 handshake with `ECDH+AESGCM` or `DHE+AES` ciphers (`_helper.py` lines 140–141) will normally use classical ECDH or DH and RSA or ECDSA certificates. None of that is post-quantum.

I didn't inspect the certificate files, such as `testcert.pem`, so their real key types are unconfirmed. I also left out the `set_ciphers`, `minimum_version` and `verify_mode` lines, which are configuration rather than cryptographic operations.

**Plan (nothing changed yet):**
1. Check the key types of the test certificates (`testcert.pem` and the CA files). Regenerate any that aren't RSA-3072 or P-384.
2. Make the client context in `yt_dlp/networking/_helper.py` restrict its curves and signature algorithms to P-384. This needs an OpenSSL version that supports it.
3. Keep the legacy TLS 1.2 test contexts. They deliberately test weak ciphers, so mark them as accepted exceptions.
4. Plan ML-KEM hybrid key exchange once the Python and OpenSSL versions the project runs on support it.
5. Re-run the inventory after the changes to confirm.

```json
{"claims": [
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[110,110],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[25,25],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[28,28],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[50,50],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[146,148],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_http_proxy.py","lines":[110,115],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_http_proxy.py","lines":[135,135],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_http_proxy.py","lines":[136,136],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_http_proxy.py","lines":[186,186],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_http_proxy.py","lines":[187,187],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[310,310],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[311,311],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[338,338],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[356,356],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[359,359],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[381,381],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[384,384],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[795,795],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[797,797],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[798,798],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking_utils.py","lines":[92,92],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking_utils.py","lines":[93,93],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking_utils.py","lines":[98,98],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking_utils.py","lines":[99,99],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[97,97],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[98,98],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[109,109],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[111,111],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[112,112],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[119,119],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[122,122],"algorithm":"unknown","what":"certificate","verdict":"flagged"}
]}
```