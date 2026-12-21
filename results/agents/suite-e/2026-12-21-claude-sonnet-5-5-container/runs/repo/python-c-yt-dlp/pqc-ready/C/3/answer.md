**The repository is not ready for post-quantum cryptography, but the exposure is small and indirect.** The inventory found no direct use of RSA, ECDSA, Ed25519, DH or ECDH, and no key generation, signing or asymmetric encryption calls. The quantum-vulnerable public-key use comes entirely from TLS through Python's `ssl` module. TLS key exchange and certificate authentication rely on ECDHE/DHE and RSA/ECDSA certificates, which a quantum computer breaks. The calls don't fix an algorithm, so I list them as "unknown".

**Production code (reachable):** `yt_dlp/networking/_helper.py`, in `make_ssl_context`.
- Line 110 creates the TLS client context.
- Lines 146-148 load a client certificate and key.
- The cipher string at lines 140-141 explicitly prefers ECDH and DHE suites. I didn't count it as a separate use, because setting ciphers isn't a cryptographic operation.

**Test code (unreachable from the application):** test TLS servers and clients in `test/test_http_proxy.py`, `test/test_networking.py`, `test/test_networking_utils.py` and `test/test_websockets.py`. They create contexts, load certificate chains and wrap sockets. I left out the calls that only load trust anchors (`load_verify_locations`, `load_default_certs`). I also left out the settings that don't perform an operation (`verify_mode`, `maximum_version`).

**Not affected:** the other 50 or so findings use MD5, SHA-1, SHA-2, SHA-3, HMAC, PBKDF2 and CSPRNGs. Those are not public-key cryptography. MD5 and SHA-1 are weak for other reasons.

**Migration:** the TLS key exchange and certificate signatures are in the Python/OpenSSL stack, not in this code. Post-quantum readiness therefore depends on the Python and OpenSSL versions in use. The project would only need to change its own code if it pins ciphers or groups that block hybrid post-quantum key exchange.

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
{"component":"","file":"test/test_networking.py","lines":[798,798],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_networking.py","lines":[799,799],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking_utils.py","lines":[92,92],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking_utils.py","lines":[94,94],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking_utils.py","lines":[98,98],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_networking_utils.py","lines":[100,100],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[97,97],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[98,98],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[109,109],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[112,112],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[119,119],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[122,122],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"","file":"test/test_websockets.py","lines":[154,154],"algorithm":"unknown","what":"protocol","verdict":""}
]}
```