I found no public-key algorithm that the code names directly, so every certificate use is flagged because none can be shown to be P-384, RSA-3072, ML-KEM or ML-DSA. I used only the scanner inventory and did not open the source files or the certificate files. The Python code has no direct key generation, signing, verification or key agreement. Its crypto is hashing (MD5, SHA-1, SHA-256, SHA-512, SHA3-512), HMAC, PBKDF2 and random-number generation. Those are not public-key algorithms and are outside this question.

**Key exchange and signatures**
- There are no direct calls for either.
- The only key-exchange setting is the cipher string at `yt_dlp/networking/_helper.py:140-141`, which allows `ECDH` and `DHE` suites. It is a configuration value, not a call, so I did not claim it. The curve or group is negotiated by OpenSSL and is not fixed in the code.

**Certificates**
- Certificate uses are `ssl` calls that load a certificate chain, CA file or default trust store.
- The algorithm is set by the PEM file or the system trust store, not by the call, so I recorded it as "unknown".
- The production use is `yt_dlp/networking/_helper.py:146-148`, which loads a user-supplied client certificate. It is reachable.
- The other 13 uses are in the test files `test_http_proxy.py`, `test_networking.py`, `test_networking_utils.py` and `test_websockets.py`. All are unreachable from the application.

**Plan (nothing changed yet)**
1. Inspect the certificate and key files the tests load, `testcert.pem` and the CA/client certificates, and record their real algorithms. Regenerate any that are not P-384 or RSA-3072 or larger.
2. In `make_ssl_context`, decide how to handle user-supplied client certificates. Either document the allowed key types or check them when loading.
3. Restrict TLS key-exchange groups to P-384 and hybrid ML-KEM once the Python and OpenSSL versions support it. The current cipher string is a configuration change, not a call to replace.
4. Leave the hash, HMAC and random-number uses alone for this migration. The MD5 and SHA-1 uses are a separate weak-hash issue.

```json
{"claims": [
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[146,148],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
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
{"component":"","file":"test/test_websockets.py","lines":[122,122],"algorithm":"unknown","what":"certificate","verdict":"flagged"}
]}
```