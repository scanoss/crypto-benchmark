**Findings:** The inventory shows no explicit key exchange, signature or key-generation call. All 107 findings are from the project's own code. The public-key surface is limited to TLS contexts and certificate loading through Python's `ssl` module. The other findings are hashes (MD5, SHA-1, SHA-256), HMAC, PBKDF2 and CSPRNG, which are not public-key algorithms.

- **Certificates:** 14 certificate loads, with `load_cert_chain`, `load_verify_locations` and `load_default_certs`. None of them fixes a key algorithm.
  - The one reachable load is `yt_dlp/networking/_helper.py:146-148`, which loads the user's client certificate.
  - The other 13 are in tests. The test cert files are loaded by name (`testcert.pem`), and the inventory doesn't show their key type.
- **TLS contexts:** `ssl.SSLContext` creation and `wrap_socket` calls. The reachable ones are in `make_ssl_context` in `_helper.py`.
  - The cipher string there allows ECDH and DHE.
  - The minimum version is TLS 1.2.
  - Neither the curve, the DH group nor the signature algorithm is fixed in code.
- **Verdicts:** Since no use is shown to be P-384, RSA-3072, ML-KEM or ML-DSA, I mark all of them "flagged". The algorithm is "unknown", so I can't confirm it meets the allowed list, and none is quantum-safe by construction. Treat these as needing review, not as confirmed violations.
- **Tests:** The test-file cases also use weak cipher strings (`SHA1:AESCCM:aDSS:eNULL:aNULL`) on purpose, to exercise failure paths.

**Plan (nothing has been changed):**
1. Find the key type of the certificate and key files used in the tests, and of the client certificates users supply. Replace any that aren't P-384 or RSA-3072.
2. In `make_ssl_context`, restrict the TLS groups and signature algorithms to P-384. Add hybrid ML-KEM groups where the OpenSSL version supports them.
3. Leave the intentionally weak test contexts as they are, and document them as deliberate.
4. Re-run the inventory to check the result.

```json
{"claims": [
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "test/test_http_proxy.py", "lines": [136, 136], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_http_proxy.py", "lines": [187, 187], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_networking.py", "lines": [311, 311], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_networking.py", "lines": [359, 359], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_networking.py", "lines": [384, 384], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_networking.py", "lines": [797, 797], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_networking.py", "lines": [798, 798], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_networking_utils.py", "lines": [93, 93], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_networking_utils.py", "lines": [99, 99], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_websockets.py", "lines": [98, 98], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_websockets.py", "lines": [111, 111], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_websockets.py", "lines": [112, 112], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_websockets.py", "lines": [122, 122], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```