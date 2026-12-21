**The repository is not ready for post-quantum cryptography.** The scanner found no direct use of RSA, ECDSA, ECDH or DH. It did find TLS use through Python's `ssl` module. TLS key exchange and certificate signatures are public-key cryptography that a quantum computer breaks, and nothing in these calls selects a post-quantum or hybrid option. I haven't confirmed which key types the certificate files hold.

- **Production code:** `yt_dlp/networking/_helper.py` builds the client TLS context (line 110) and loads a client certificate (lines 146-148). It is the only reachable code in the findings.
- **Tests:** the other TLS contexts, `wrap_socket` calls and certificate loads are all in test files (`test_http_proxy.py`, `test_networking.py`, `test_networking_utils.py`, `test_websockets.py`). The scanner marks them unreachable from the application.
- **Not counted:** the MD5, SHA-1, SHA-256 and HMAC findings, because hashes and MACs are not broken by Shor's algorithm. I also left out `set_ciphers`, `minimum_version` and `maximum_version`, which are configuration rather than operations.

```json
{"claims": [
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[110,110],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[146,148],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[135,135],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[136,136],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[140,140],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[186,186],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[187,187],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[188,188],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[310,310],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[311,311],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[312,312],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[338,338],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[339,339],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[356,356],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[359,359],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[360,360],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[381,381],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[384,384],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[385,385],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[795,795],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[797,797],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[798,798],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[799,799],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking_utils.py","lines":[92,92],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking_utils.py","lines":[93,93],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_networking_utils.py","lines":[94,94],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking_utils.py","lines":[98,98],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking_utils.py","lines":[99,99],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_networking_utils.py","lines":[100,100],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[97,97],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[98,98],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[109,109],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[111,111],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[112,112],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[119,119],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[122,122],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[154,154],"algorithm":"unknown","what":"protocol","verdict":""}
]}
```