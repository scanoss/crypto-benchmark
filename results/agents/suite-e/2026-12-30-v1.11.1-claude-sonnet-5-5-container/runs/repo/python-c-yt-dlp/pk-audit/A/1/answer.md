I found six public-key uses in yt-dlp's own code. All of them use RSA or finite-field Diffie-Hellman, so I flagged all six. I changed nothing. I read the call sites only for the two RSA key-size questions (`wrestleuniverse.py` and `adn.py`). I did not open `ohdave_rsa_encrypt` in `_utils.py`.

**Flagged: public-key algorithms outside P-384, RSA-3072, ML-KEM and ML-DSA**
- `yt_dlp/extractor/wrestleuniverse.py:129-130` generates an RSA-2048 key, then builds an RSA-OAEP (SHA-1) cipher.
- `yt_dlp/extractor/bilibili.py:2241-2242` imports a server-supplied RSA public key and encrypts the password with PKCS#1 v1.5.
- `yt_dlp/extractor/adn.py:211` does a raw RSA public-key operation with a hard-coded key, `pow(m, e, n)`. The modulus looks like about 1024 bits (I did not count it), so it is below RSA-3072.
- `yt_dlp/utils/_utils.py:4437` does the same raw RSA operation inside `ohdave_rsa_encrypt`.
- `yt_dlp/extractor/goplay.py:372` computes the client public value A in an SRP login, `pow(g, a, N)`. This is finite-field Diffie-Hellman.
- `yt_dlp/extractor/goplay.py:322-324` is the rest of that SRP exchange.

**Allowed: TLS contexts**
The TLS contexts in `yt_dlp/networking/_helper.py` don't fix an algorithm. The negotiated key exchange and certificates depend on the server. The cipher string asks for ECDH and DHE, but names no curve or key size. Whether they meet your list is therefore unknown, so I marked them "allowed". The same goes for the test-server contexts and the certificate loads in the tests.

I did not report hashing or HMAC (MD5, SHA-1, SHA-256) or AES. You asked about key exchange, signatures and certificates, and those are not public-key algorithms.

**Plan, before any change**
1. Replace the RSA uses in `wrestleuniverse.py` and `bilibili.py` where the remote service allows it. Those services dictate their own algorithms, so this probably needs a fallback or a documented exception.
2. Keep `adn.py`, `_utils.py` and `goplay.py` as documented exceptions. The remote services fix the RSA and SRP protocols, so the project can't change them on its own.
3. For TLS in `_helper.py`, consider restricting the cipher string to groups on your list once Python and OpenSSL support ML-KEM hybrids. Test it against real servers before shipping.
4. Add tests for the replacements and re-run this audit.

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2241], "algorithm": "RSA", "what": "key", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2242, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [211, 211], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [4437, 4437], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [372, 372], "algorithm": "DH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [322, 324], "algorithm": "DH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [25, 25], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [50, 50], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_http_proxy.py", "lines": [135, 136], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "test/test_http_proxy.py", "lines": [186, 187], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "test/test_networking.py", "lines": [310, 311], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "test/test_networking.py", "lines": [356, 359], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "test/test_networking.py", "lines": [381, 384], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "test/test_networking.py", "lines": [795, 798], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "test/test_networking_utils.py", "lines": [92, 93], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "test/test_websockets.py", "lines": [97, 98], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "test/test_websockets.py", "lines": [109, 112], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "test/test_websockets.py", "lines": [119, 122], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"}
]}
```