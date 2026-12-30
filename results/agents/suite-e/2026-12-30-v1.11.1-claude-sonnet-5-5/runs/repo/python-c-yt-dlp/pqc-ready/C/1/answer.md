**Short answer:** The repository is not post-quantum ready, but its exposure is small. I found no direct use of RSA, ECDSA, ECDH, DH, Ed25519 or similar in the project's own code. The only quantum-vulnerable public-key use is through TLS, which the Python `ssl` module provides.

**Where the exposure is**
- `yt_dlp/networking/_helper.py:110` creates the client TLS context with `ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)`. Every HTTPS connection yt-dlp makes goes through it.
  - TLS 1.2 or later uses ECDHE or DHE key exchange and certificate signatures (RSA or ECDSA). A quantum computer breaks all of these.
  - Lines 140–141 restrict the cipher list to `ECDH+…` and `DHE+…` suites. That pins the key exchange to classical elliptic-curve and finite-field Diffie-Hellman.
  - Line 142 sets the minimum version to TLS 1.2.
- `yt_dlp/networking/_helper.py:146-148` loads a client certificate and key with `load_cert_chain`. The key type depends on the file the user supplies, so I recorded it as "unknown". It is most likely RSA or ECDSA.
- `yt_dlp/networking/_helper.py:25`, `28` and `50` load trust-store certificates. These are certificate handling, not a call that fixes an algorithm, so I did not count them as separate uses.

**What is not affected**
- The symmetric and hash primitives the scanner found are AES, HMAC-SHA-1, HMAC-SHA-256 and HMAC-SHA-512, SHA-1, SHA-256, SHA-512, SHA3-512 and MD5. A quantum computer does not break these in the way it breaks public-key schemes. Some are weak for classical reasons, such as MD5 and SHA-1.
- The random-number calls and the Windows DPAPI call (`cookies.py:1089`) are not public-key operations.

**Test code**
- The test files (`test/test_networking.py`, `test/test_websockets.py`, `test/test_http_proxy.py`) create TLS server contexts and load certificates the same way. They are test fixtures, not production behavior, so I left them out of the claims.
- Most of the test findings are marked unreachable by the scanner.

**Limits**
- Everything above comes from the scanner inventory. I did not open the source files myself, so the claims below rest on the scanner's findings alone.
- The scanner can miss hand-written big-integer cryptography. One example is the SRP handshake in `goplay.py`, which the scanner did not flag as public-key cryptography.
- The migration depends on the Python `ssl` module and OpenSSL, plus the `websockets` library. yt-dlp has no control over how those handle post-quantum key exchange.

```json
{"claims": [
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": "vulnerable"}
]}
```