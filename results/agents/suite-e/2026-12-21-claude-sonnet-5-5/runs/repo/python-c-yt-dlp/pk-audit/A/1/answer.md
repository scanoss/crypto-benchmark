**Inventory (yt-dlp, Python source only)**

Key exchange, signatures and certificates:
- **RSA-2048 key generation** (`wrestleuniverse.py:129`), with RSA-OAEP decryption (SHA-1) at lines 130 and 136. The RSA-2048 key is flagged because it is not RSA-3072. I did not add separate claims for the OAEP lines, because the RSA key is already covered.
- **RSA PKCS#1 v1.5 encryption** of a login password with a key fetched from the server (`bilibili.py:2241-2242`). I could not see the key size, so I flagged it as an RSA use that is not RSA-3072.
- **Raw RSA encryption** with `pow()` and PKCS#1 padding (`adn.py:209-212`). The key size comes from the `_RSA_KEY` class attribute (I did not read its value), so I flagged it.
- **`ohdave_rsa_encrypt`** (`_utils.py:4436-4437`) is a textbook RSA `pow()` helper. Nothing calls it, but the helper itself performs the operation, so I flagged it.
- **TLS client context** (`networking/_helper.py:110`) with a TLS 1.2 or later minimum. Its cipher string allows ECDH and DHE (`_helper.py:140-141`). The algorithm and curve are not fixed by the call, so I recorded it as "unknown" and "allowed".
- **Client certificate loading** (`_helper.py:146`). The key type comes from the user's file, so the algorithm is "unknown" and the verdict is "allowed".
- **Trust-store loading** (`_helper.py:25` and `_helper.py:50`). This loads CA certificates and the algorithm is not fixed by the call. I did not add claims for these.
- **TLS server contexts and certificate loading in tests** (`test_networking.py`, `test_http_proxy.py`, `test_websockets.py`). The algorithm is not fixed by the code, so I recorded these as "unknown" and "allowed". I listed a representative few of them rather than every one.

I found no ECDSA, Ed25519, X25519 or DSA calls, and no ML-KEM or ML-DSA.

**Plan (nothing changed)**
1. Replace RSA-2048 key generation in `wrestleuniverse.py` with RSA-3072 or larger, if the server accepts it. Otherwise document the exception.
2. For the bilibili and adn extractors, the server dictates the key and padding, so they can't be migrated unilaterally. Record them as third-party protocol constraints.
3. Remove `ohdave_rsa_encrypt`, since nothing uses it.
4. For TLS, restrict the cipher and group configuration to P-384 and hybrid ML-KEM once the Python/OpenSSL build supports it.

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2241], "algorithm": "RSA", "what": "key", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2242, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [209, 212], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [4436, 4437], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_networking.py", "lines": [310, 312], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "test/test_http_proxy.py", "lines": [135, 136], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_websockets.py", "lines": [97, 98], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}
]}
```