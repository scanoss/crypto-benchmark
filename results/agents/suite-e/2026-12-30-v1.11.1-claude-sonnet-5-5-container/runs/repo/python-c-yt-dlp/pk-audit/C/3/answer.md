I found no public-key operation in this project that fixes an algorithm. The inventory has 143 findings, all in the project's own code: AES, MD5, SHA-1/SHA-256/SHA-512/SHA3-512, HMAC, PBKDF2, CSPRNG and DPAPI, plus Python `ssl` calls. There are no calls that generate, sign with, or agree keys with RSA, ECC, DH, ML-KEM or ML-DSA. I read the inventory only and did not open the source files.

**Certificates (17 calls).** These are `ssl` calls that load certificates or CA bundles (`load_cert_chain`, `load_verify_locations`, `load_default_certs`). The key type comes from the PEM file or the CA store, so the code doesn't show it. I can't confirm any of them is P-384 or RSA-3072, so I mark all 17 "flagged". Each needs its actual key type checked.
- `yt_dlp/networking/_helper.py` has the production calls: lines 25, 28, 50 and 146-148.
- The rest are in `test/` (HTTP proxy, networking, websockets), using `testcert.pem` and similar files.

**TLS and key exchange.** Key exchange is negotiated by OpenSSL, not chosen in the code.
- `yt_dlp/networking/_helper.py:110` opens a TLS client context. The algorithm is unknown, so I mark it "flagged".
- `yt_dlp/networking/_helper.py:140-141` sets a cipher string that allows ECDH and DHE. That includes non-P-384 curves and classical DH, so I mark it "flagged".
- The test servers use weak legacy cipher strings, including `aDSS`. I did not claim these separately.

**Plan (nothing changed yet):**
1. Check the key type of the test certificate files (`testcert.pem` and the CA files). Replace any that aren't P-384 or RSA-3072.
2. Decide whether the client TLS context should be restricted to P-384 groups. Python's `ssl` module has no direct control over key-exchange groups. Doing so would need OpenSSL configuration or `set_ecdh_curve`.
3. Plan ML-KEM hybrid key exchange once the runtime's OpenSSL supports it.
4. The hash, MAC and AES findings are out of scope for this public-key question.

```json
{"claims": [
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
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[25,25],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[28,28],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[50,50],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[146,148],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[110,110],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[140,141],"algorithm":"ECDH","what":"key-exchange","verdict":"flagged"}
]}
```