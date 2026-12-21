I found six uses in the project's own code that involve public-key algorithms, and five of them are flagged. Nothing was changed.

This is yt-dlp. There are no P-384, ML-KEM or ML-DSA uses, and no signature or certificate parsing beyond TLS contexts.

**Inventory**
- **RSA-2048 key generation (flagged):** `wrestleuniverse.py:129` calls `Cryptodome.RSA.generate(2048)`.
- **RSA-OAEP decryption (flagged):** `wrestleuniverse.py:130` builds the cipher with `PKCS1_OAEP` and SHA-1. That is RSA-2048, below the allowed RSA-3072.
- **RSA key parse and PKCS#1 v1.5 encryption (flagged):** `bilibili.py:2241-2242` imports a server public key and encrypts the password with it. The key size comes from the server, so it is not fixed here.
- **Raw RSA encryption (flagged):** `adn.py:210-211` uses a hardcoded public key with `pow`. `utils/_utils.py:4437` does the same in `rsa_verify`-style textbook RSA with a caller-supplied key. Neither fixes a key size.
- **SRP over a finite-field group (flagged):** `goplay.py:322-324` and `goplay.py:372` do modular exponentiation for the AWS Cognito login. This is a Diffie-Hellman-style key exchange, so I flagged it as DH.
- **TLS contexts (allowed):** `networking/_helper.py:110` creates the client `SSLContext` and `:146` loads a client certificate chain. The test servers at `test_networking.py:310-311` and `test_websockets.py:97-98` load a test certificate. The code does not fix a key or signature algorithm, so I marked these allowed. The algorithms are negotiated by the TLS library, and the certificate's own algorithm is not visible here. This is a judgement call.

Symmetric ciphers and hashes (AES, MD5, SHA-1, SHA-256, HMAC) are outside the key-exchange, signature and certificate scope, so I left them out of the claims.

**Plan (not yet executed)**
1. Check whether the RSA uses can move to ML-KEM or RSA-3072 or larger. The ADN, Bilibili and Wrestle Universe uses are fixed by third-party servers, so they cannot be upgraded unilaterally.
2. For the Wrestle Universe key, raise it to 3072 bits only if the server accepts that.
3. The GoPlay SRP exchange is dictated by AWS Cognito. Document it as an accepted exception.
4. Record the TLS contexts as depending on the system OpenSSL, and track post-quantum TLS support there.
5. Add a test that fails when a new public-key use appears.

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2241], "algorithm": "RSA", "what": "key", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2242, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [211, 211], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [4437, 4437], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [322, 324], "algorithm": "DH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [372, 372], "algorithm": "DH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_networking.py", "lines": [310, 311], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_websockets.py", "lines": [97, 98], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}
]}
```