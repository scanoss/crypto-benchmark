**No, this repository is not ready for post-quantum cryptography.** Every public-key use I found is quantum-vulnerable (RSA or TLS), and none of it uses a post-quantum algorithm. The scanner's summary lists only symmetric and hash algorithms, such as MD5, SHA-1, SHA-256 and HMAC. So I found the public-key uses by reading the source and the scanner's TLS findings.

**RSA, from `yt_dlp/`**
- `extractor/adn.py:209-211` pads a message and encrypts it with a hard-coded RSA public key (`_RSA_KEY`, exponent 65537) using raw `pow(m, e, n)`. This is RSA public-key encryption.
- `extractor/bilibili.py:2241-2242` imports a server-supplied RSA public key and encrypts the login password with PKCS#1 v1.5.
- `extractor/wrestleuniverse.py:129` generates a 2048-bit RSA key pair.
- `extractor/wrestleuniverse.py:130` creates an RSA-OAEP cipher from that key.
- `extractor/wrestleuniverse.py:136` decrypts data with that RSA-OAEP cipher.
- `extractor/wrestleuniverse.py:140` exports the RSA public key to DER.
- `utils/_utils.py:4437` is `ohdave_rsa_encrypt`, a raw RSA modular exponentiation. Only a unit test calls it (`test/test_utils.py`, around line 1782). I did not read the test, so I haven't claimed that call.

**TLS, which uses classical key exchange and certificates**
- `yt_dlp/networking/_helper.py:110` creates the client TLS context (`ssl.SSLContext(PROTOCOL_TLS_CLIENT)`). This is the reachable path for all of yt-dlp's HTTPS traffic.
- `yt_dlp/networking/_helper.py:140-141` restricts the ciphers to ECDH and DHE suites. These are quantum-breakable key exchanges.
- The test servers also create TLS contexts that load a certificate chain. They are in `test/test_http_proxy.py` (lines 135 and 186), `test/test_networking.py` (lines 310, 338, 356, 381 and 795) and `test/test_websockets.py` (lines 97, 109 and 119). I list only some of these in the JSON below.

I found no signature, Ed25519, X25519 or ECDSA calls made directly. The Python `ssl` module and the optional pycryptodomex package supply all the asymmetric cryptography. Moving to post-quantum algorithms would depend on those libraries and on the servers yt-dlp talks to. The RSA uses in the extractors are fixed by third-party site protocols, so the project can't change them on its own.

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [209, 211], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [136, 136], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [140, 140], "algorithm": "RSA", "what": "key", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [4437, 4437], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "test/test_http_proxy.py", "lines": [135, 135], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "test/test_http_proxy.py", "lines": [186, 186], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "test/test_networking.py", "lines": [310, 310], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "test/test_networking.py", "lines": [338, 338], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "test/test_networking.py", "lines": [356, 356], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "test/test_networking.py", "lines": [381, 381], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "test/test_networking.py", "lines": [795, 795], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "test/test_websockets.py", "lines": [97, 97], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "test/test_websockets.py", "lines": [109, 109], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "test/test_websockets.py", "lines": [119, 119], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"}
]}
```