**No, the repository is not ready.** It uses RSA, finite-field Diffie-Hellman-style SRP and TLS key exchange with certificates. A quantum computer breaks all of these, and I found no post-quantum algorithm anywhere. The inventory flagged nothing itself (every finding has pqc status "none", "not_applicable" or "unassessed"), so these claims come from searching the source.

**RSA and modular-exponentiation uses**
- `yt_dlp/extractor/adn.py:210-211`: RSA encryption of a padded message with a hard-coded public key, using `pow(m, e, n)`.
- `yt_dlp/utils/_utils.py:4437`: a generic RSA encryption helper, `pow(payload, exponent, modulus)`.
- `yt_dlp/extractor/bilibili.py:2241-2242`: an RSA public key is imported, and the password is encrypted with PKCS#1 v1.5.
- `yt_dlp/extractor/wrestleuniverse.py:129`: a 2048-bit RSA key pair is generated.
- `yt_dlp/extractor/wrestleuniverse.py:130`: an RSA-OAEP cipher is created from that key.
- `yt_dlp/extractor/wrestleuniverse.py:139`: the public key is exported to DER, and `decrypt` (line 136) uses the cipher to decrypt responses.
- `yt_dlp/extractor/goplay.py:322, 324, 372`: SRP, a finite-field Diffie-Hellman-style exchange (`pow(g, x, N)`) used for AWS Cognito login.

**TLS (key exchange and certificate authentication)**
- `yt_dlp/networking/_helper.py:110`: the client TLS context. Lines 131-141 restrict the ciphers to ECDH and DHE suites, which are quantum-breakable.
- `yt_dlp/networking/_helper.py:146-148`: client certificate and key loading with `load_cert_chain`.
- `yt_dlp/networking/_helper.py:25, 28, 50`: loading of CA certificates for X.509 verification. These are not scored as claims.
- Test-only TLS servers (`test/test_websockets.py:97-122`, `test/test_networking.py`, `test/test_http_proxy.py`) use RSA or ECC certificates via `load_cert_chain`. I haven't listed these as claims.

The inventory also found DPAPI, AES, HMAC, SHA-1, SHA-256 and MD5. These are symmetric, hash or OS-level uses, so I left them out.

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [210, 211], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [4437, 4437], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [322, 324], "algorithm": "DH", "what": "key-exchange", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [372, 372], "algorithm": "DH", "what": "key-exchange", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [140, 141], "algorithm": "ECDH", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": "vulnerable"}
]}
```