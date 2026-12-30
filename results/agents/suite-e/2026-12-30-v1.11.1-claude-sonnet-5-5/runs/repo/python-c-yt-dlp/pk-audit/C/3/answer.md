I found no public-key algorithm in this repository that is pinned to P-384, RSA-3072, ML-KEM or ML-DSA. I made no changes, and I haven't read the source files themselves. Everything below comes from the scanner's inventory.

**What the inventory shows**
- There are no direct signature, key-exchange or key-generation calls. All the public-key use goes through Python's `ssl` module.
- **Certificates:** There are 17 certificate loads (`load_cert_chain`, `load_verify_locations`, `load_default_certs`). They are in `yt_dlp/networking/_helper.py` and in the tests. None of them fixes a key type. The key type depends on the PEM files and the system or certifi trust stores.
- **TLS key exchange:** `make_ssl_context` in `_helper.py` creates a TLS client context with a minimum of TLS 1.2. Its cipher string allows `ECDH` and `DHE` suites. That leaves the curve and group to OpenSSL's defaults, so P-384 is not enforced. The context has no post-quantum key exchange.
- **Legacy test servers:** In `test_networking.py` and `test_websockets.py` the servers cap TLS at 1.2 and use the cipher string `SHA1:AESCCM:aDSS:eNULL:aNULL`. That string includes DSS (DSA) authentication and anonymous suites. This is test-only code.
- **Other crypto:** The other findings are AES, MD5, SHA-1, SHA-256 and HMAC. They aren't public-key algorithms, so I left them out.

**Verdicts**
- **Flagged:** I flagged every use below, because none of them can be shown to be P-384, RSA-3072, ML-KEM or ML-DSA. That includes the "unknown" ones. If you would rather leave unresolved cases unflagged, change those to "allowed".
- **Allowed:** None.

**Plan (nothing changed yet)**
1. Find the key type of each certificate the tests load (`testcert.pem`, `testcacert.pem` and similar). Regenerate any that aren't P-384 or RSA-3072 or larger.
2. In `make_ssl_context`, restrict ECDH to the P-384 curve. Python's `ssl` module has no direct call for this on a client context, so this needs a decision, for example through OpenSSL config.
3. Wait for Python and OpenSSL to support ML-KEM hybrid groups. The code can't choose these today without a dependency change.
4. Remove the DSS and anonymous suites from the test cipher strings, unless the tests exist specifically to exercise legacy servers.
5. Re-run the inventory to confirm.

```json
{"claims": [
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[110,110],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[140,141],"algorithm":"ECDH","what":"key-exchange","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[146,148],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[25,25],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[28,28],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[50,50],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[98,98],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[111,111],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[112,112],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[122,122],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[121,121],"algorithm":"DSA","what":"key-exchange","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[311,311],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[359,359],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[384,384],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[797,798],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[358,358],"algorithm":"DSA","what":"key-exchange","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[383,383],"algorithm":"DSA","what":"key-exchange","verdict":"flagged"},
{"component":"","file":"test/test_http_proxy.py","lines":[136,136],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_http_proxy.py","lines":[187,187],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking_utils.py","lines":[93,93],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking_utils.py","lines":[99,99],"algorithm":"unknown","what":"certificate","verdict":"flagged"}
]}
```