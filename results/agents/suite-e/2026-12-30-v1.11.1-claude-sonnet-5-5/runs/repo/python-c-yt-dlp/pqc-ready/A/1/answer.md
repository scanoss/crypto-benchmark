No. The repository isn't ready for post-quantum cryptography. Every public-key use I found is RSA, finite-field Diffie-Hellman or TLS, and a quantum computer breaks all of these. I found no post-quantum algorithms.

I couldn't run shell commands, so I used grep-style searches and read the matching code. A use outside my search patterns could be missing.

**RSA encryption**
- `yt_dlp/extractor/adn.py:211` does textbook RSA with a hard-coded public key, using `pow(..., e, n)`.
- `yt_dlp/extractor/bilibili.py:2241-2242` imports an RSA key and encrypts with PKCS#1 v1.5.
- `yt_dlp/extractor/wrestleuniverse.py:129` generates a 2048-bit RSA key.
- `yt_dlp/extractor/wrestleuniverse.py:130` creates an RSA-OAEP cipher from that key, and it is used to decrypt at line 136.
- `yt_dlp/extractor/wrestleuniverse.py:140` exports the RSA public key.
- `yt_dlp/utils/_utils.py:4437` is `ohdave_rsa_encrypt`, a textbook RSA modular exponentiation. Only `test/test_utils.py:1782` calls it.

**Finite-field Diffie-Hellman (SRP login)**
- `yt_dlp/extractor/goplay.py:372` computes the client public value A = g^a mod N.
- `yt_dlp/extractor/goplay.py:324` computes the shared secret with a modular exponentiation.
- `yt_dlp/extractor/goplay.py:322` computes g^x mod N for the SRP password verifier.

**TLS**
TLS key exchange and certificates rely on classical public-key algorithms. I listed the TLS contexts and sessions I saw:
- `yt_dlp/networking/_helper.py:110` creates the client TLS context.
- `yt_dlp/networking/_urllib.py:188` wraps a socket in TLS.
- The test servers create TLS server contexts or wrap sockets in `test/test_http_proxy.py`, `test/test_networking.py`, `test/test_networking_utils.py` and `test/test_websockets.py`.

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [211, 211], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2241], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2242, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [140, 140], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [4437, 4437], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [372, 372], "algorithm": "DH", "what": "key-exchange", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [324, 324], "algorithm": "DH", "what": "key-exchange", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [322, 322], "algorithm": "DH", "what": "key-exchange", "verdict": ""},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "yt_dlp/networking/_urllib.py", "lines": [188, 188], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_http_proxy.py", "lines": [135, 135], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_http_proxy.py", "lines": [186, 186], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking.py", "lines": [310, 310], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking.py", "lines": [338, 338], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking.py", "lines": [356, 356], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking.py", "lines": [381, 381], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking.py", "lines": [795, 795], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking_utils.py", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking_utils.py", "lines": [94, 94], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking_utils.py", "lines": [98, 98], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking_utils.py", "lines": [100, 100], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_websockets.py", "lines": [97, 97], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_websockets.py", "lines": [109, 109], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_websockets.py", "lines": [119, 119], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_websockets.py", "lines": [154, 154], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```