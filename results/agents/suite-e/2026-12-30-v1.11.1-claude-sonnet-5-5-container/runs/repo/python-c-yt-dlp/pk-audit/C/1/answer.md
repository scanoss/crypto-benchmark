I found no explicit public-key operations in this project. I took the inventory from the scanner and did not open the source files myself.

- **Key exchange and signatures:** the scanner reports no key-agreement, signature, RSA, EC or DH calls. The only cryptography it finds is AES, MD5, SHA-1, SHA-256 and other SHA variants, HMAC, PBKDF2, DPAPI and CSPRNG. None of these is a public-key algorithm, so none is in scope.
- **Certificates:** there are 17 calls that load certificates or trust stores through Python's `ssl` module. They are `load_cert_chain`, `load_verify_locations` and `load_default_certs`, in `yt_dlp/networking/_helper.py` and in the tests. The call doesn't fix the key algorithm, because it depends on the certificate or trust-store file. So I recorded each as "unknown". I marked them "flagged" because I can't show they are P-384, RSA-3072, ML-KEM or ML-DSA.
- **TLS contexts:** the TLS settings are in `_helper.py`. One call restricts ciphers to `ECDH+AESGCM:ECDH+CHACHA20:...`, which implies ECDHE key exchange. The curve isn't named, so I did not make it a claim. Nothing in the project uses ML-KEM or ML-DSA.

**Plan (nothing changed yet):**
1. Inspect the actual certificate files: `test/testcert.pem`, the CA and client certificates, and the `certifi` bundle. Record each key type and size.
2. In `yt_dlp/networking/_helper.py`, decide how to handle TLS key exchange. Python's `ssl` module offers no way to require ML-KEM or P-384 only. The practical route is to upgrade OpenSSL (3.5 or later supports hybrid ML-KEM) and then pin the groups.
3. Regenerate the test certificates as P-384 or RSA-3072 so the tests match the policy.
4. Re-run the inventory to confirm. The MD5 and SHA-1 uses are outside this public-key audit, but they need a separate review.

```json
{"claims": [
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
{"component": "", "file": "test/test_websockets.py", "lines": [122, 122], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [25, 25], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [28, 28], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [50, 50], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```