I found the public-key uses below. Nothing has been changed. The project is yt-dlp. Its public-key use is small: RSA in a few extractors, SRP in one, and TLS and certificate handling in the networking layer.

**Inventory and verdicts**
- **RSA-2048 key generation** (`wrestleuniverse.py:129`) is flagged, because RSA-2048 is below RSA-3072.
- **RSA-OAEP decryption** (`wrestleuniverse.py:130`) is flagged for the same reason. The key is the 2048-bit one generated at line 129.
- **RSA PKCS#1 v1.5 encryption** (`bilibili.py:2241-2242`) is flagged. The server supplies the key, and its size is not fixed in the code. RSA is allowed only at 3072 bits, so I treat it as flagged.
- **Raw RSA `pow` encryption** (`adn.py:211`) is flagged. The embedded key is about 1024 bits.
- **OHDave RSA** (`utils/_utils.py:4437`) is flagged. The only caller I found is a test, and the key size is set by the caller.
- **SRP** (`goplay.py:322, 324, 372`) is flagged. This is a finite-field Diffie-Hellman-style exchange with a modular `pow`.
- **TLS client context** (`networking/_helper.py:110`) is flagged. Its cipher string selects ECDH and DHE suites. The curve and certificate algorithm are negotiated, so they are not fixed.
- **TLS server contexts in tests** (`test_networking.py`, `test_http_proxy.py`, `test_websockets.py`) are flagged for the same reason. They load `testcert.pem` and also cap the version at TLS 1.2 in some tests.
- **Trust-store loading** (`networking/_helper.py:25, 28, 50`) is allowed. It parses certificates without fixing an algorithm.
- **Client certificate loading** (`networking/_helper.py:146`) is allowed. It parses a certificate without fixing an algorithm.

**Not reported**
- AES, MD5, SHA-1, SHA-256, HMAC and PBKDF2 are symmetric or hash uses. They are not public-key algorithms, so I did not report them.
- My searches were broad, so a rarer public-key use in the large extractor directory could be missing.

**Plan, before any change**
1. Replace RSA-2048 in the `wrestleuniverse` extractor with RSA-3072 if the remote service accepts it. If the service is fixed at 2048, document that as an exception, since it is a third-party protocol.
2. Treat the `bilibili`, `adn`, `goplay` and OHDave uses as dictated by the remote services. They cannot be migrated unilaterally, so I would record them as accepted exceptions.
3. In the TLS context, restrict the cipher and group configuration to P-384. Add hybrid ML-KEM groups once the Python and OpenSSL versions support them.
4. Regenerate `testcert.pem` with P-384 or RSA-3072 for the tests.

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [211, 211], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [4437, 4437], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [322, 322], "algorithm": "DH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [324, 324], "algorithm": "DH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [372, 372], "algorithm": "DH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [25, 25], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [28, 28], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [50, 50], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_http_proxy.py", "lines": [135, 136], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "test/test_http_proxy.py", "lines": [186, 187], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "test/test_networking.py", "lines": [310, 311], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "test/test_networking.py", "lines": [356, 359], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "test/test_networking.py", "lines": [381, 384], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "test/test_networking.py", "lines": [795, 798], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "test/test_websockets.py", "lines": [97, 98], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "test/test_websockets.py", "lines": [109, 112], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "test/test_websockets.py", "lines": [119, 122], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```