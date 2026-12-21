The repository is not ready for post-quantum cryptography, though its exposure is small. The scanner found no direct RSA, ECDSA, DH or similar calls. The only public-key use is TLS through Python's `ssl` module, plus certificate loading. TLS key exchange and certificate signatures are what a quantum computer breaks.

**Production code (reachable):** `yt_dlp/networking/_helper.py`, in `make_ssl_context`:
- Line 110 creates a TLS client context.
- Lines 146-148 load a client certificate and key when one is supplied.
- Lines 140-141 restrict the cipher list to ECDH and DHE suites, which confirms classical key exchange.
- Nothing there sets post-quantum groups or hybrid key exchange.

**Test code (unreachable from the application):**
- `test/test_http_proxy.py`: TLS server contexts at lines 135 and 186, with certificate loads at lines 136 and 187.
- `test/test_networking.py`: TLS server contexts at lines 310, 338, 356, 381 and 795. Certificate loads are at lines 311, 359, 384, 797 (CA) and 798.
- `test/test_networking_utils.py`: client contexts at lines 92, 94, 98 and 100. CA and default certificate loads are at lines 93 and 99.
- `test/test_websockets.py`: server contexts at lines 97, 109, 119 and 154. Certificate loads are at lines 98, 111 (CA), 112 and 122.

I did not list the `wrap_socket` calls, which only use these contexts. I also left out the hash, HMAC, MD5 and SHA findings, since those are not public-key cryptography.

The migration work is therefore concentrated in `make_ssl_context`. It depends on the OpenSSL version in use supporting hybrid post-quantum key exchange.

```json
{"claims": [
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[110,110],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[146,148],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[135,135],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[136,136],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[186,186],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[187,187],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[310,310],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[311,311],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[338,338],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[356,356],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[359,359],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[381,381],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[384,384],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[795,795],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[797,798],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_networking_utils.py","lines":[92,92],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking_utils.py","lines":[93,93],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_networking_utils.py","lines":[94,94],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking_utils.py","lines":[98,98],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking_utils.py","lines":[99,99],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_networking_utils.py","lines":[100,100],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[97,97],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[98,98],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[109,109],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[111,112],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[119,119],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[122,122],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[154,154],"algorithm":"unknown","what":"protocol","verdict":""}
]}
```