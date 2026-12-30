No post-quantum-vulnerable public-key operation is called directly in this repository. The inventory has no RSA, ECDSA, ECDH, DH, DSA, Ed25519 or X25519 call in the project's Python code. The project's own algorithms are AES, MD5, SHA-1, SHA-256, SHA-512, SHA3-512, HMAC and PBKDF2. A quantum computer doesn't break these in the way it breaks public-key cryptography.

The exposure is in TLS, which uses the Python `ssl` module and negotiates key exchange and certificate signatures. Those are classical (ECDHE, RSA or ECDSA) and a quantum computer breaks them. The code doesn't fix the algorithm, so I list each as "unknown".

- **Production code:** `yt_dlp/networking/_helper.py` creates the client TLS context at line 110. The cipher list at lines 140-141 prefers ECDH, and the client certificate is loaded at lines 146-148. Lines 25, 28 and 50 load trust roots, which is certificate handling and not a key operation, so I haven't listed them.
- **Tests:** these create TLS servers and clients with `ssl.SSLContext`. The reachable ones are in `test/test_websockets.py` and `test/test_http_proxy.py`. The others in `test/test_networking.py` and `test/test_networking_utils.py` are marked unreachable.
- **Not covered:** `yt_dlp/networking/_websockets.py:159-172` opens a TLS websocket connection, but the scanner marks it unreachable, so I left it out.

The repository has no post-quantum algorithm and no hybrid key exchange configured. Any post-quantum readiness would come from the Python and OpenSSL version it runs on, not from this code.

The `verdict` field is empty because you didn't name any verdict values.

```json
{"claims": [
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[110,110],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[140,141],"algorithm":"ECDH","what":"protocol","verdict":""},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[146,148],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[97,98],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[109,112],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[119,122],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[110,115],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[135,140],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[186,188],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[310,312],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[338,339],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[356,360],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[381,385],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[795,799],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking_utils.py","lines":[92,100],"algorithm":"unknown","what":"protocol","verdict":""}
]}
```