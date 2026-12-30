I found no P-384, ML-KEM or ML-DSA use anywhere. Every public-key use I found is RSA or finite-field Diffie-Hellman, and I flagged all of those. I only read files and changed nothing. The plan is at the end.

**Inventory**
- **RSA-2048 key generation** (`wrestleuniverse.py:129`): `RSA.generate(2048)` creates a key, which is below RSA-3072. Flagged.
- **RSA-OAEP decryption** (`wrestleuniverse.py:130`): the cipher uses the key above with SHA-1. Flagged.
- **RSA key import and PKCS#1 v1.5 encryption** (`bilibili.py:2241-2242`): it uses a server-supplied key, so the size is not fixed. Flagged.
- **Raw RSA encryption with `pow`** (`adn.py:211`): it uses a hard-coded RSA key with PKCS#1 padding. Flagged.
- **Raw RSA encryption with `pow`** (`utils/_utils.py:4437`): this is `ohdave_rsa_encrypt`. Flagged.
- **SRP key agreement** (`goplay.py:322-324`, `372`): this is a Diffie-Hellman-style exchange over a large prime modulus, using `pow` on `big_n`. Flagged.
- **Cipher string** (`networking/_helper.py:140`): it permits ECDH and DHE suites with no curve fixed. Flagged.
- **TLS client context** (`networking/_helper.py:110`): the context fixes no algorithm. Allowed.
- **Client certificate loading** (`networking/_helper.py:146`): it loads a user-supplied certificate and its algorithm is not fixed. Allowed.
- **Test TLS servers** (`test/test_networking.py:312`, `test/test_http_proxy.py:136`, `test/test_websockets.py:98`): these load `testcert.pem` and the algorithm is not fixed. Allowed.

**Plan (nothing changed yet)**
1. Replace RSA-2048 and RSA-with-unknown-size with at least RSA-3072, or with P-384 or ML-KEM where the remote server allows it. The `adn.py`, `bilibili.py` and `goplay.py` uses are fixed by the remote service's protocol, so they cannot be changed from this side. I would document those as accepted exceptions.
2. For `wrestleuniverse.py`, raise the key size to 3072 and move OAEP to SHA-256 if the server accepts it.
3. Restrict the TLS cipher string to P-384 curves and drop DHE, and check the test certificates.
4. Add a test that fails if any new public-key use appears outside the allowed set.

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [211, 211], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [4437, 4437], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [322, 324], "algorithm": "DH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [372, 372], "algorithm": "DH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [140, 141], "algorithm": "ECDH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_networking.py", "lines": [310, 312], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_http_proxy.py", "lines": [135, 136], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_websockets.py", "lines": [97, 98], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}
]}
```