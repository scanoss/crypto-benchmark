I found no explicit public-key calls in this project, so there is nothing to confirm as P-384, RSA-3072, ML-KEM or ML-DSA. The inventory has no RSA, ECDSA, ECDH, DH, Ed25519, ML-KEM or ML-DSA calls. The public-key uses it does show are the Python `ssl` module's certificate loading and TLS context creation, and in those calls the key and certificate algorithm comes from a file or the TLS library, not from the code. I flagged each of them, because none can be shown to be on the allowed list.

**What the inventory shows**
- **Certificates (14 findings):** all are `load_cert_chain`, `load_verify_locations` or `load_default_certs` calls. 13 are in tests and unreachable. One is reachable: `yt_dlp/networking/_helper.py:146-148`, the client certificate.
- **TLS contexts (35 protocol findings):**
  - Reachable ones: `make_ssl_context` in `_helper.py` creates a client context at line 110. It sets a minimum of TLS 1.2 and a cipher string with ECDH/DHE suites (`_helper.py:140-142`). Those settings are configuration and I did not report them as separate uses.
  - Test servers: they create TLS server contexts and wrap sockets. Some deliberately use weak ciphers (`SHA1:AESCCM:aDSS:eNULL:aNULL`).
- **Other crypto:** the rest is symmetric or hash use (MD5 ×23, SHA-1, SHA-256, HMAC). These are not public-key algorithms and are out of scope for the flag.
- **Not reported:** I did not report the `wrap_socket` calls separately. They use the contexts already listed.

**Plan (nothing changed yet)**
1. Find out which key types the certificates use: the test certs (`testcert.pem` and the CA files) and any user-supplied client certificate. This needs a file check outside this inventory.
2. In `make_ssl_context`, restrict the key-exchange groups to P-384, and to ML-KEM hybrids where the Python and OpenSSL versions support them. Keep the TLS 1.2 minimum.
3. Regenerate the test certificates as P-384 or RSA-3072. Drop the `aDSS` test cipher string, or keep it only for the tests that check rejection of weak ciphers.
4. Re-run the scan to confirm no flagged items remain.

```json
{"claims": [
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[146,148],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[110,110],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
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
{"component":"","file":"test/test_http_proxy.py","lines":[135,135],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_http_proxy.py","lines":[186,186],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[310,310],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[338,338],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[356,356],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[381,381],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[795,795],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking_utils.py","lines":[92,92],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking_utils.py","lines":[94,94],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking_utils.py","lines":[98,98],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking_utils.py","lines":[100,100],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[97,97],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[109,109],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[119,119],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[154,154],"algorithm":"unknown","what":"protocol","verdict":"flagged"}
]}
```