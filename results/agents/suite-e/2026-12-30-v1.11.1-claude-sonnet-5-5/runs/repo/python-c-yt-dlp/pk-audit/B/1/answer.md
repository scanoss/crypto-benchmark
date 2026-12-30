I found no key exchange or signature call in this repository. The scanner reports 143 findings, and none of them is a direct use of RSA, ECDSA, Ed25519, X25519, DH or any other public-key primitive. The public-key material appears only through Python's `ssl` module and the `websockets` library, and in those calls the algorithm is set by a PEM file or by TLS negotiation.

**What the inventory shows**
- **Certificates:** 17 findings. They are `load_cert_chain`, `load_verify_locations` and `load_default_certs` calls in `yt_dlp/networking/_helper.py` and in the tests. The private-key findings are the same `load_cert_chain` calls, so I did not claim them again.
- **TLS sessions and contexts:**
  - `ssl.SSLContext` creation, `wrap_socket` and `wrap_bio` appear in `yt_dlp/networking/_helper.py` and the tests.
  - `websockets.sync.client.connect` appears in `yt_dlp/networking/_websockets.py`.
  - `set_ciphers`, `minimum_version`, `maximum_version`, `verify_mode` and `set_alpn_protocols` are settings, not uses, so I left them out.
- **Hashes and MACs:** MD5, SHA-1, SHA-256, SHA-512, SHA3-512 and HMAC calls are not public-key algorithms, so they are outside this audit.
- **Not usable:** the scanner reports the PQC status of these findings as "none" or "not applicable", so it tells us nothing about the algorithms.

**Verdicts**
- Every claim below has the algorithm "unknown", because the call doesn't fix one. I cannot show that any of them is P-384, RSA-3072, ML-KEM or ML-DSA, so I marked all of them "flagged". Treat that as "unverified", not as "confirmed weak".
- Most of the findings are in test code, and the scanner marks many of them unreachable.
- Two places are worth a closer look because they affect real runtime behaviour. `yt_dlp/networking/_helper.py` builds the client TLS context, and its cipher string allows `ECDH` and `DHE` key exchange. That is the main place where classical key exchange is negotiated.
- Some tests set `SHA1:AESCCM:aDSS:eNULL:aNULL` as the cipher string, which allows DSS authentication and weak ciphers.

**Plan (nothing changed yet)**
1. Inspect the certificate and key files the tests load, such as `testcert.pem` and the CA file. Record their key type and size, then regenerate any that are not P-384 or RSA-3072.
2. In `make_ssl_context`, decide on the TLS policy. Either restrict the key-exchange groups to P-384 and ML-KEM hybrids, or document that the Python `ssl` module and OpenSSL control this.
3. Check which TLS and OpenSSL versions are in use. ML-KEM and ML-DSA support depends on OpenSSL 3.5 or later, and the standard `ssl` module doesn't expose group selection directly.
4. Run the tests again after each change, starting with `test_networking.py` and `test_websockets.py`.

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
{"component":"","file":"test/test_http_proxy.py","lines":[110,115],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_http_proxy.py","lines":[135,135],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_http_proxy.py","lines":[140,140],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_http_proxy.py","lines":[186,186],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_http_proxy.py","lines":[188,188],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[310,310],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[312,312],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[338,338],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[339,339],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[356,356],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[360,360],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[381,381],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[385,385],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[795,795],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[799,799],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking_utils.py","lines":[92,92],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking_utils.py","lines":[94,94],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking_utils.py","lines":[98,98],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_networking_utils.py","lines":[100,100],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[97,97],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[109,109],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[119,119],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[154,154],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[110,110],"algorithm":"unknown","what":"protocol","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_websockets.py","lines":[159,172],"algorithm":"unknown","what":"protocol","verdict":"flagged"}
]}
```