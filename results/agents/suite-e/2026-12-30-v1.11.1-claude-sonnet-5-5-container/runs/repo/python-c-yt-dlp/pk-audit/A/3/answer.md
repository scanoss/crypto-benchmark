I read the code only and changed nothing. The repository is yt-dlp. I found no key exchange or signature code of its own. Its public-key uses are RSA and TLS contexts, plus certificate loading through the standard library.

**Flagged (RSA, which is not RSA-3072):**
- `yt_dlp/extractor/adn.py:210-211` encrypts with a hard-coded 1024-bit RSA public key and PKCS#1 padding. It does this with a raw `pow`.
- `yt_dlp/extractor/wrestleuniverse.py:129-130` generates an RSA-2048 key. It builds a PKCS1_OAEP cipher with SHA-1.
- `yt_dlp/extractor/bilibili.py:2241-2242` imports a server-supplied RSA public key. It encrypts the password with PKCS#1 v1.5. The key size is set by the server, so I treated it as not RSA-3072.
- `yt_dlp/utils/_utils.py:4437` is `ohdave_rsa_encrypt`, a raw RSA `pow`. The unit test at `test/test_utils.py:1782` calls it with a 512-bit modulus. I flagged both.

**Allowed (no fixed algorithm, and no flagged public-key algorithm):**
- `yt_dlp/networking/_helper.py:110` creates the TLS client context. The cipher string at lines 140-141 allows ECDH and DHE suites, but the TLS library negotiates the curves and groups.
- `yt_dlp/networking/_helper.py:146` loads the client certificate chain.
- The test servers create TLS server contexts and load `test/testcert.pem`. I did not inspect that certificate's key type, so it needs checking. I didn't list each test call as its own claim.

I did not inventory symmetric or hash uses (AES, MD5, SHA), because the question is about public-key algorithms.

**Plan (nothing changed yet):**
1. Replace the RSA uses with an allowed algorithm. The server must support it, because these are third-party site protocols. Where a server requires RSA, use at least RSA-3072 and document the exception.
2. In `wrestleuniverse.py`, raise the generated key to RSA-3072 and drop SHA-1 if the server accepts that.
3. Check the key type of `test/testcert.pem`. Regenerate it as P-384 or RSA-3072 if it is something else.
4. Add a test that fails when a new RSA or ECC key below the allowed parameters appears.

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [210, 211], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2241], "algorithm": "RSA", "what": "key", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2242, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [4437, 4437], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "test/test_utils.py", "lines": [1781, 1783], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}
]}
```