This is yt-dlp. I found no P-384, ML-KEM or ML-DSA use anywhere. The public-key uses are RSA (yt-dlp's own extractor code, and one via `pycryptodomex`), an SRP-style discrete-log exchange, and TLS/certificate handling.

**Inventory**
- **RSA encryption (flagged, extractors and utils):**
  - `adn.py:210-211` is textbook RSA with a hard-coded public key and PKCS#1 padding of a 128-byte block, so about 1024 bits.
  - `bilibili.py:2241-2242` imports a server RSA public key and encrypts with PKCS1_v1_5.
  - `wrestleuniverse.py:129-130` generates an RSA-2048 key and uses it with OAEP.
  - `_utils.py:4437` is the OHDave RSA helper, a raw `pow`.
- **Key exchange (flagged):** `goplay.py:322,324,372` does SRP-style modular exponentiation (Cognito SRP, finite-field DH type). It is not one of the allowed algorithms.
- **TLS and certificates:** the TLS contexts and certificate loading don't fix a key algorithm, so I recorded them as "unknown" and set them to allowed. I can't show they use anything outside the allowed list.
  - Production: `networking/_helper.py:110` creates the client context, and `networking/_helper.py:146-148` loads the client certificate. The CA loading at `_helper.py:25,28,50` could also count as certificate uses. I left those out.
  - Tests: the server contexts and `load_cert_chain` calls in `test_networking.py`, `test_websockets.py` and `test_http_proxy.py`. I included only a representative few below.
- **Not reported:** hashes and HMACs (MD5, SHA-1, SHA-256, etc.) and AES are not public-key algorithms, so I left them out. The cipher string at `_helper.py:141` is a config value, not a use.

**Plan (nothing changed yet)**
1. Replace the RSA uses. Those that must match a remote service's format (`adn`, `bilibili`) can only change if the service moves, so document them as externally imposed.
2. For `wrestleuniverse`, raise the key to RSA-3072 if the server accepts it.
3. Leave SRP in `goplay` as a protocol requirement of AWS Cognito and record it as an accepted exception.
4. Check what key type the test certificate (`testcert.pem`) uses, and regenerate it as P-384 or RSA-3072 if needed.
5. Track ML-KEM hybrid support in the TLS stack, which is not yet available in the Python `ssl` module.

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [210, 211], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [4437, 4437], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [322, 324], "algorithm": "DH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [372, 372], "algorithm": "DH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_networking.py", "lines": [310, 312], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "test/test_websockets.py", "lines": [97, 98], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_http_proxy.py", "lines": [186, 188], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"}
]}
```