Findings from the audit. I changed nothing.

**Inventory of public-key uses**
- `yt_dlp/extractor/wrestleuniverse.py:129`: generates a 2048-bit RSA key. It is not RSA-3072, so it is flagged.
- `yt_dlp/extractor/wrestleuniverse.py:130`: RSA-OAEP decryption with SHA-1 (the `PKCS1_OAEP` cipher object). Flagged.
- `yt_dlp/extractor/bilibili.py:2241`: parses a server-supplied RSA public key. Flagged.
- `yt_dlp/extractor/bilibili.py:2242`: RSA PKCS#1 v1.5 encryption of the password. Flagged.
- `yt_dlp/extractor/adn.py:211`: raw RSA through `pow()` with a hard-coded 1024-bit-class key. Flagged.
- `yt_dlp/utils/_utils.py:4437`: `ohdave_rsa_encrypt`, RSA via `pow()`. Flagged.
- `yt_dlp/extractor/goplay.py:322,324,372`: `pow()` modular exponentiation in an SRP-style finite-field exchange. This is a DH-like key agreement and is flagged. I did not read this file; I inferred the exchange from the `pow()` lines in the grep output.
- `yt_dlp/networking/_helper.py:110`: opens a TLS client context. The key exchange is negotiated by OpenSSL, so the algorithm is unknown. Allowed, because it fixes no algorithm.
- `yt_dlp/networking/_helper.py:146`: loads a client certificate chain. The algorithm depends on the user's certificate. Allowed (unknown).
- The test files create TLS server contexts and load `testcert.pem` (the certificate's algorithm is not shown to me). I list one example below and have not listed every instance.

**Plan (nothing changed yet)**
1. Replace RSA-2048 in `wrestleuniverse.py` with RSA-3072 or larger. The server dictates the scheme, so this needs checking against the service.
2. For the bilibili, adn and goplay cases the remote service fixes the algorithm and key size. These can't be migrated unilaterally, so I'd document them as accepted exceptions.
3. Pin TLS groups in `_helper.py` to P-384 or hybrid ML-KEM once the Python and OpenSSL versions support it.
4. Check the test certificates and regenerate them with P-384 or RSA-3072 if they use something else.

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2241], "algorithm": "RSA", "what": "key", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2242, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [211, 211], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [4437, 4437], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [372, 372], "algorithm": "DH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_networking.py", "lines": [311, 311], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}
]}
```