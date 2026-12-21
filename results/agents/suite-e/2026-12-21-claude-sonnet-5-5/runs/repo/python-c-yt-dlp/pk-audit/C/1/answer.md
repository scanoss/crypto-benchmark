I inventoried the repository's key exchange, signatures and certificates and found no signature, key-generation or explicit key-exchange calls. The only public-key surface is Python `ssl` usage, and the algorithm is never fixed in code. I flagged any use whose algorithm can't be shown to be P-384, RSA-3072, ML-KEM or ML-DSA. I didn't change any files.

**Reachable code (`yt_dlp/networking/_helper.py`, `make_ssl_context`)**
- Line 110 opens a TLS client context (`PROTOCOL_TLS_CLIENT`). The key exchange and signature are negotiated at runtime, so I flagged it.
- Lines 140-141 set the cipher list `ECDH+AESGCM:ECDH+CHACHA20:ECDH+AES:DHE+AES`. This allows ECDH on any curve and finite-field DH, not just P-384. There is no ML-KEM, so I flagged it.
- Lines 146-148 load a client certificate chain. Its key type depends on the user's file, so I flagged it.
- Lines 119, 125 and 142 set ALPN, `DEFAULT` ciphers and the minimum TLS version. They don't name a public-key algorithm, so I left them out as non-uses.

**Test code (unreachable from the application)**
- The tests build TLS server contexts and load `testcert.pem` and `cacertfn` through `load_cert_chain` and `load_verify_locations`.
- The key type of those test certificates is not shown in the source, so I flagged them.
- Several of these tests set `aDSS` ciphers (DSA), which is not allowed.
- I included only the certificate loads below. The `SSLContext`, `wrap_socket` and cipher-setting calls are the same TLS setups and are not listed individually.

**Plan (nothing executed yet)**
1. Inspect the test certificates and keys in `test/testdata` to identify their algorithms. Regenerate them as P-384 or RSA-3072 if they aren't already.
2. In `make_ssl_context`, restrict the cipher and curve set to P-384 (`set_ecdh_curve("secp384r1")`) and drop `DHE`.
3. Add a hybrid ML-KEM group once the Python or OpenSSL build supports it.
4. Document that the client certificate's algorithm is the user's choice, and optionally validate it on load.
5. Drop `aDSS` from the test cipher strings, or keep it only where a test deliberately checks for weak ciphers.

```json
{"claims": [
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[110,110],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[140,141],"algorithm":"ECDH","what":"key-exchange","verdict":"flagged"},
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