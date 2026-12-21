The scanner found no explicit public-key primitives in the project's Python files. It found no RSA, ECDSA, Ed25519, DH or ECDH calls, and no ML-KEM or ML-DSA. The public-key use is all through Python's `ssl` module. In each case the call doesn't fix an algorithm, so I can't show that any of it is P-384, RSA-3072, ML-KEM or ML-DSA. I flagged all of it as "unknown", and you may want to treat these as lower-confidence flags. I haven't changed anything.

**Certificates (14 `ssl` loads; the algorithm is set by the certificate files, which I didn't see)**
- `yt_dlp/networking/_helper.py:146-148` loads the client certificate and key. This is the only reachable one.
- The other 13 are in the tests (`test_http_proxy`, `test_networking`, `test_networking_utils`, `test_websockets`). None is reachable from the application.

**Key exchange (cipher-suite settings)**
- `yt_dlp/networking/_helper.py:140-141` sets `ECDH+AESGCM:ECDH+CHACHA20:ECDH+AES:DHE+AES`. This allows ECDH and DHE with any curve or group, and it isn't limited to P-384. It is reachable.
- `test/test_networking.py:358` and `:383`, and `test/test_websockets.py:121`, set `aDSS`, which is DSA authentication. They are test-only and unreachable.

**TLS contexts and sockets (35 protocol findings)**
- These are `ssl.SSLContext` creation, `wrap_socket`, version settings and similar calls. The two I listed as claims are `_helper.py:110` (reachable) and `_helper.py:142` (the TLS 1.2 minimum). The rest are in tests and unreachable. I haven't listed the other protocol findings as claims, because they select no algorithm.

**Not public-key**
- The inventory also has MD5, SHA-1, SHA-256 and HMAC uses. They are outside the public-key rule, so I didn't list them.

**Plan (nothing done yet)**
1. Confirm which key types the certificate files use: the test certificates in `test/testdata`, and any client certificates users supply.
2. Restrict the `_helper.py` cipher string to P-384 key exchange and groups. Add hybrid or ML-KEM groups once Python's `ssl` and OpenSSL support them.
3. Remove the DSA (`aDSS`) test cipher settings, or keep them only where a test needs them. Regenerate the test certificates as RSA-3072 or P-384.
4. Run the networking and websocket tests to check nothing regresses.

```json
{"claims": [
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[146,148],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[140,141],"algorithm":"ECDH","what":"key-exchange","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[110,110],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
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
{"component":"","file":"test/test_networking.py","lines":[358,358],"algorithm":"DSA","what":"key-exchange","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[383,383],"algorithm":"DSA","what":"key-exchange","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[121,121],"algorithm":"DSA","what":"key-exchange","verdict":"flagged"}
]}
```