I found no public-key algorithm in this repository that is explicitly P-384, RSA-3072, ML-KEM or ML-DSA. The scanner (107 findings, all project code) never sees the key type, because every certificate and TLS use goes through Python's `ssl` module. The key type comes from the PEM files or from the OpenSSL defaults. I could not verify any of them against the allowed list, so I flagged all of them. I did not open the PEM files or the source files myself; everything here comes from the scanner output.

**Inventory**
- **Signatures:** none are called directly. There is no RSA, ECDSA or Ed25519 code. The HMAC, MD5, SHA-1 and SHA-2 uses are symmetric or hash operations, so they are outside the public-key question.
- **Key exchange:** the only place the cipher suites are configured is `yt_dlp/networking/_helper.py`, which is reachable. It restricts the suites to `ECDH+AESGCM:ECDH+CHACHA20:ECDH+AES:DHE+AES` at line 140. That sets no curve or group, so the actual key-exchange algorithm is unknown. It still permits plain ECDH and finite-field DHE, and neither is ML-KEM. Line 110 opens the client TLS context (`PROTOCOL_TLS_CLIENT`) that those settings apply to.
- **Certificates:** 14 certificate loads.
  - **Production, reachable:** `yt_dlp/networking/_helper.py:146-148` loads a client certificate and key supplied by the user.
  - **Tests, unreachable:** the others load PEM files or trust stores in `test/test_http_proxy.py`, `test_networking.py`, `test_networking_utils.py` and `test_websockets.py`.
- **Test-only TLS servers:** several test servers deliberately use `SHA1:AESCCM:aDSS:eNULL:aNULL` with TLS 1.2. `aDSS` means DSA authentication, which is a legacy public-key algorithm. I did not claim those lines separately, because the test contexts they sit in are unreachable.

**Plan (nothing has been changed)**
1. Inspect `testcert.pem`, `testcert` and the CA files to find out what key type they use. Replace anything that is not P-384 or RSA-3072 with P-384 or RSA-3072 test certificates.
2. In `_helper.py`, decide on the key-exchange policy. Python's `ssl` module can't select ML-KEM directly. It depends on the OpenSSL version, which would need a hybrid group such as X25519MLKEM768. Until that is available, restrict the allowed groups to P-384 and document the gap.
3. Tell users that client certificates passed through `client_certificate` must use P-384 or RSA-3072. Optionally add a check that warns when they don't.
4. Remove the `aDSS` suites from the test servers unless a test needs them to exercise the failure path.
5. Re-run the inventory afterwards and confirm that no flagged items remain.

```json
{"claims": [
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [140, 141], "algorithm": "ECDH", "what": "key-exchange", "verdict": "flagged"},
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