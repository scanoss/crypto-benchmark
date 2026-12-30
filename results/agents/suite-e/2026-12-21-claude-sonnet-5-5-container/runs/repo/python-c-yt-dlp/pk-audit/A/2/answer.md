This is yt-dlp. I only read the code and changed nothing. The audit found no key exchange, signature or certificate use that is P-384, RSA-3072, ML-KEM or ML-DSA, and no uses of ML-KEM or ML-DSA at all. The public-key uses I found are the following.

**Flagged**
- **`yt_dlp/extractor/wrestleuniverse.py:129`**: generates an RSA-2048 key. RSA is only allowed at 3072 bits, so this is flagged.
- **`yt_dlp/extractor/wrestleuniverse.py:130`**: RSA-OAEP with SHA-1, using that key. Flagged.
- **`yt_dlp/extractor/bilibili.py:2241`**: imports a public RSA key that the server supplies. Its size isn't fixed in the code, so I flagged it.
- **`yt_dlp/extractor/bilibili.py:2242`**: RSA PKCS#1 v1.5 encryption of the login password. Flagged.
- **`yt_dlp/extractor/adn.py:210–211`**: raw RSA encryption with a hard-coded key, done as modular exponentiation (`pow`). I did not measure the key size. Flagged.
- **`yt_dlp/utils/_utils.py:4437`**: `ohdave_rsa_encrypt`, RSA with a modulus supplied by the caller. Flagged.
- **`yt_dlp/extractor/goplay.py:322,324,372`**: AWS Cognito SRP, which uses modular exponentiation in a finite-field Diffie-Hellman group. This is flagged as DH.

**Allowed**
- **`yt_dlp/networking/_helper.py:110`**: the TLS client context. The code does not fix a key-exchange or signature algorithm, so I marked it allowed.
- **`yt_dlp/networking/_helper.py:145–147`**: loading a client certificate chain. Same reasoning, allowed.

I left out the test-only TLS server contexts, the hashes, HMACs and AES uses. Those are not public-key operations.

**Plan (nothing changed yet)**
1. Move the RSA login and API encryption (bilibili, adn, wrestleuniverse, `ohdave_rsa_encrypt`) to RSA-3072 where the server lets us pick the key size. Where the remote service dictates the key, it can't be fixed on the client side. Record those as accepted exceptions.
2. Drop SHA-1 from the OAEP in wrestleuniverse, if the server accepts it.
3. The goplay SRP is a protocol the service dictates, so record it as an exception.
4. TLS is handled by OpenSSL. Migration there means a newer OpenSSL with hybrid ML-KEM and P-384 groups. It isn't a code change in this repository.

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2241], "algorithm": "RSA", "what": "key", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2242, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [210, 211], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [4437, 4437], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [322, 322], "algorithm": "DH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [324, 324], "algorithm": "DH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [372, 372], "algorithm": "DH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [145, 147], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}
]}
```