I made no changes. The inventory has no explicit public-key calls: no RSA, ECDSA, Ed25519, DH, ECDH, ML-KEM or ML-DSA. Its other findings are AES, MD5, SHA-1, SHA-2 and HMAC, which are not public-key algorithms and so are out of scope. I did not open the source files, so this rests on the scanner's findings alone.

**What it does contain**
- **Certificates (17 findings):** these are `ssl` calls to `load_cert_chain`, `load_verify_locations` and `load_default_certs`. They load certificates and keys from files, certifi, the OS store or client-cert options. The calls don't say which key type the certificate holds.
- **TLS and key exchange (37 findings):** these are `ssl.SSLContext` creations, `set_ciphers` calls and a `websockets` connect. The key exchange and signature algorithms are negotiated at runtime. The code only configures them.
  - `yt_dlp/networking/_helper.py:140-141` restricts ciphers to ECDH and DHE suites. That is classical key exchange, so it is not ML-KEM.
  - `test/test_networking.py` and `test/test_websockets.py` set `'SHA1:AESCCM:aDSS:eNULL:aNULL'`. That allows DSS (DSA) authentication and null ciphers. Both are deliberately legacy, test-only settings.

**Verdicts.** None of these calls fixes an algorithm, so I can't show that any of them uses P-384, RSA-3072, ML-KEM or ML-DSA. I set every public-key-related claim to "flagged" and the algorithm to "unknown". Nothing is "allowed".

**Plan (nothing changed yet)**
1. Find out which key types the certificates actually use. Check `test/testcert.pem` and the CA files, and the user-supplied client certificate path in `make_ssl_context`.
2. Decide the TLS policy in `make_ssl_context`. Python's `ssl` module can't yet enforce ML-KEM or ML-DSA, so this depends on the OpenSSL version and its supported groups. Pin the groups to P-384 where possible, and move to a hybrid ML-KEM group once OpenSSL supports it.
3. Replace the test certificates with P-384 or RSA-3072 ones. Keep the legacy DSS and SHA1 cipher tests, but label them as intentional.
4. Add a test that checks the negotiated group and the certificate key type.

```json
{"claims": [
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[25,25],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[28,28],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[50,50],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[146,148],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[110,110],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[125,125],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[140,141],"algorithm":"ECDH","what":"key-exchange","verdict":"flagged"},
{"component":"","file":"test/test_http_proxy.py","lines":[136,136],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_http_proxy.py","lines":[187,187],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[311,311],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[359,359],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[384,384],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[797,797],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[798,798],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[358,358],"algorithm":"DSA","what":"key-exchange","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[383,383],"algorithm":"DSA","what":"key-exchange","verdict":"flagged"},
{"component":"","file":"test/test_networking_utils.py","lines":[93,93],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking_utils.py","lines":[99,99],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[98,98],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[111,111],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[112,112],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[122,122],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[121,121],"algorithm":"DSA","what":"key-exchange","verdict":"flagged"}
]}
```