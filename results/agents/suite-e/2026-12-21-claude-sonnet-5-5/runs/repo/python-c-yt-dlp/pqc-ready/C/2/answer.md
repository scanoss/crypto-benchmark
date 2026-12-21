**No, the repository is not ready for post-quantum cryptography.** I found four direct uses of RSA, which a quantum computer breaks. There is also TLS use whose key exchange is classical.

**Direct public-key uses**
- `yt_dlp/extractor/adn.py:211`: textbook RSA encryption with a hard-coded 1024-bit public key (`_RSA_KEY`, modulus and exponent 65537). It is done with `pow(..., e, n)` on PKCS#1-padded data.
- `yt_dlp/extractor/bilibili.py:2241`: parses an RSA public key received from the server (`RSA.importKey`).
- `yt_dlp/extractor/bilibili.py:2242`: RSA PKCS#1 v1.5 encryption of the password.
- `yt_dlp/extractor/wrestleuniverse.py:129`: generates a 2048-bit RSA key pair.
- `yt_dlp/extractor/wrestleuniverse.py:130`, `136`: RSA-OAEP decryption with that key, using SHA-1 as the hash. Line 130 creates the cipher and line 136 decrypts.
- `yt_dlp/extractor/wrestleuniverse.py:140`: exports the RSA public key in DER format.

**TLS**
- `yt_dlp/networking/_helper.py:110` is the only TLS client context the application itself creates. It is reachable, and the key exchange and server certificate checks are done by Python's `ssl` module and OpenSSL.
- The cipher list at line 140 selects `ECDH` and `DHE` suites, which are classical key exchanges.
- Line 146 loads a client certificate whose key type is whatever the user supplies.
- The other 14 TLS contexts and certificate loads are in the test files (`test/test_http_proxy.py`, `test/test_networking.py`, `test/test_networking_utils.py`, `test/test_websockets.py`). They create test servers and clients using the bundled `testcert.pem`. I did not read that certificate, so I don't know its key type. Whether the TLS use is quantum-vulnerable depends on the OpenSSL build, not on this code.

I did not find any use of ECDSA, Ed25519, X25519, DSA or Diffie-Hellman in the code. The cipher-list strings (`ECDH`, `DHE`, `aDSS`) are only configuration values. The remaining inventory entries are hashes, HMACs and AES, which a quantum computer does not break outright.

I did not report `ohdave_rsa_encrypt` (`yt_dlp/utils/_utils.py:4424`) as a use. It is a defined function, but I found no calls to it.

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [211, 211], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2241], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2242, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [136, 136], "algorithm": "RSA", "what": "public-key-encryption", "verdict": ""},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [140, 140], "algorithm": "RSA", "what": "key", "verdict": ""},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": ""}
]}
```