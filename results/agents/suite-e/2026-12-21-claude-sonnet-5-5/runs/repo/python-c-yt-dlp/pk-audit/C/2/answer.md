I found no key exchange, signature or certificate use in this repository that pins an algorithm, so I flagged each one. All the findings are Python `ssl` calls. The inventory lists no key generation, signing or verification calls, and I did not read the source files beyond the inventory. Nothing was changed. The plan is at the end.

**Certificates (14 findings, algorithm "unknown")**
- `yt_dlp/networking/_helper.py:146-148` is the only reachable one. `load_cert_chain` loads a user-supplied client certificate, so its key type depends on the user's file.
- The other 13 are unreachable test code that loads PEM files or trust stores: `test_http_proxy.py`, `test_networking.py`, `test_networking_utils.py` and `test_websockets.py`. The key type in `testcert.pem` is not visible to the scanner.
- I flagged all of them because the calls do not show a P-384 or RSA-3072 key.

**Key exchange (TLS)**
- `yt_dlp/networking/_helper.py:140-141` is reachable. The cipher string is `ECDH+AESGCM:ECDH+CHACHA20:ECDH+AES:DHE+AES`. It allows ECDH on any curve and finite-field DH, which is not limited to P-384 and has no ML-KEM, so I flagged it.
- `_helper.py:110` opens the client TLS context, `_helper.py:125` sets `set_ciphers('DEFAULT')`, and `_helper.py:142` sets a TLS 1.2 minimum. These calls do not fix a public-key algorithm, so I flagged them as "unknown".
- `test_networking.py:358` and `:383`, and `test_websockets.py:121`, set `'SHA1:AESCCM:aDSS:eNULL:aNULL'`. `aDSS` means DSA authentication, so I flagged these as DSA. They are unreachable test code.

**Other TLS contexts in tests**
- The remaining test contexts, `ssl.SSLContext(PROTOCOL_TLS_SERVER)` and `wrap_socket`, are unreachable and fix no algorithm. I did not list them as claims.

**Allowed:** none. No P-384, RSA-3072, ML-KEM or ML-DSA use is visible.

**Plan (nothing executed yet)**
1. Check the key types of `test/testcert.pem` and the CA files, and regenerate them as P-384 or RSA-3072 if needed.
2. Pin the curves in `make_ssl_context` with `set_ecdh_curve('secp384r1')`. Drop the `DHE+AES` ciphers, and restrict the cipher list to ECDHE.
3. Make the test cipher strings that use `aDSS` explicit test-only exceptions.
4. ML-KEM or ML-DSA in TLS depends on the Python `ssl` and OpenSSL build, so I'd track it as a dependency upgrade.
5. Document that the user's client certificate key type is outside the project's control.

```json
{"claims": [
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[146,148],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[140,141],"algorithm":"ECDH","what":"key-exchange","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[110,110],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[125,125],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[142,142],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_http_proxy.py","lines":[136,136],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_http_proxy.py","lines":[187,187],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[311,311],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[359,359],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[384,384],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[797,797],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[798,798],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking_utils.py","lines":[93,93],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking_utils.py","lines":[99,99],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[98,98],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[111,111],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[112,112],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[122,122],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[358,358],"algorithm":"DSA","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[383,383],"algorithm":"DSA","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[121,121],"algorithm":"DSA","what":"protocol","verdict":"flagged"}
]}
```