**The repository is not ready for post-quantum cryptography.** The inventory found no direct use of RSA, ECDSA, ECDH, DH or any other public-key algorithm in the project's own code. The quantum-vulnerable public-key use comes from TLS, through Python's `ssl` module. A TLS handshake negotiates key exchange and certificate signatures, and Shor's algorithm breaks those. The scanner can't see which key-exchange or signature algorithm is negotiated, so I list each claim as "unknown". Nothing in the code configures a post-quantum or hybrid key exchange.

I relied on the inventory's findings alone and did not open the source files. The other findings are hashes, HMACs, a PBKDF2 key-derivation call and random-number generation. A quantum computer doesn't break those the way it breaks public-key schemes, so I left them out.

**Production code (reachable)**
- `yt_dlp/networking/_helper.py:110` creates the client TLS context (`ssl.SSLContext(PROTOCOL_TLS_CLIENT)`).
- `yt_dlp/networking/_helper.py:125` and `:140-141` set the cipher lists. The second list is `ECDH+AESGCM:ECDH+CHACHA20:ECDH+AES:DHE+AES`, so it pins classical ECDH and DH key exchange.
- `yt_dlp/networking/_helper.py:146-148` loads a client certificate and private key with `load_cert_chain`.

**Test code (the inventory marks these unreachable)**
- `test/test_http_proxy.py:135` and `:140`, and `:186` and `:188`, create TLS server contexts and wrap sockets.
- `test/test_networking.py` does the same at lines 310, 312, 338, 339, 356, 360, 381, 385, 795 and 799.
- `test/test_networking_utils.py` creates client contexts at lines 92, 94, 98 and 100.
- `test/test_websockets.py` creates contexts at lines 97, 109, 119 and 154.

The test files also load certificates and keys, for example `test_networking.py:311`. I left those loads out of the claims.

**Migration**
The classical public-key exposure is TLS in `yt_dlp/networking/_helper.py`. Moving that to post-quantum key exchange depends on the Python and OpenSSL versions in use, because the code only calls the standard `ssl` module. The cipher list at lines 140-141 would also need to allow hybrid groups.

```json
{"claims": [
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[110,110],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[125,125],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[140,141],"algorithm":"ECDH","what":"protocol","verdict":""},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[146,148],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[135,135],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[140,140],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[186,186],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_http_proxy.py","lines":[188,188],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[310,310],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[312,312],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[338,338],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[339,339],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[356,356],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[360,360],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[381,381],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[385,385],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[795,795],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[799,799],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking_utils.py","lines":[92,92],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking_utils.py","lines":[94,94],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking_utils.py","lines":[98,98],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking_utils.py","lines":[100,100],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[97,97],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[109,109],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[119,119],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[154,154],"algorithm":"unknown","what":"protocol","verdict":""}
]}
```