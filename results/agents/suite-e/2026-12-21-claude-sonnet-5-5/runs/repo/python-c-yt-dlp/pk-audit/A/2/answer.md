I found 11 uses of public-key cryptography in the project, and 7 are flagged. This is a static read of the code, and I did not change any files. The hashing, HMAC and AES uses are out of scope for your question, so I didn't inventory them.

**Flagged (not P-384, RSA-3072, ML-KEM or ML-DSA):**
- `yt_dlp/extractor/adn.py:210-211`: textbook RSA encryption with a hard-coded public key, using `pow` on a message padded in the code. The key's exact size isn't confirmed.
- `yt_dlp/extractor/bilibili.py:2241`: parses a server-supplied RSA public key. Its size isn't fixed by the code.
- `yt_dlp/extractor/bilibili.py:2242`: RSA PKCS#1 v1.5 encryption of the login password.
- `yt_dlp/extractor/wrestleuniverse.py:129`: generates an RSA-2048 key, which is below 3072.
- `yt_dlp/extractor/wrestleuniverse.py:130`: RSA-OAEP decryption setup, with SHA-1 as the OAEP hash.
- `yt_dlp/extractor/goplay.py:322-324`: SRP-style finite-field Diffie-Hellman, where the client computes the shared secret with `pow` and the pool modulus.
- `yt_dlp/extractor/goplay.py:372`: the client's SRP public value A is computed as `g^a mod N`, which is finite-field DH.

**Allowed (the call fixes no algorithm):**
- `yt_dlp/networking/_helper.py:110-142`: the TLS client context. It requires TLS 1.2 or later, and the cipher list is ECDH and DHE. The curve and key-exchange group are negotiated by OpenSSL, so none of them is named in the code.
- `yt_dlp/networking/_helper.py:146-148`: loads the user's client certificate and key. The key type depends on the file.
- `yt_dlp/networking/_helper.py:28`: loads the default CA certificates into the context.
- `yt_dlp/networking/_helper.py:93`-area helpers aren't reported; the other trust-store loading, `ssl_load_certs`, falls under the same call as line 28.

I left out the test servers (`test/test_networking.py`, `test/test_websockets.py`, `test/test_http_proxy.py`). They load PEM test certificates and I didn't open those files, so I can't say which key types they hold. `ohdave_rsa_encrypt` in `yt_dlp/utils/_utils.py:4424` is an RSA helper, but only a test calls it, so I didn't report it.

**Plan (nothing changed yet):**
1. Replace the RSA uses in `adn.py`, `bilibili.py` and `wrestleuniverse.py`. The servers choose these schemes, so they can't be swapped without upstream changes. I'd record them as external-protocol constraints.
2. For `wrestleuniverse.py`, move to at least RSA-3072 if the server accepts it, and replace the SHA-1 OAEP hash.
3. Treat the `goplay.py` SRP exchange as a third-party (AWS Cognito) protocol constraint.
4. For TLS, restrict the cipher and group configuration to P-384 and ML-KEM hybrids once the Python and OpenSSL versions support them.
5. Check the test certificate key types.

```json
{"claims": [
{"component": "", "file": "yt_dlp/extractor/adn.py", "lines": [210, 211], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2241, 2241], "algorithm": "RSA", "what": "key", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [2242, 2242], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [129, 129], "algorithm": "RSA", "what": "key-generation", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/wrestleuniverse.py", "lines": [130, 130], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [322, 324], "algorithm": "DH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/extractor/goplay.py", "lines": [372, 372], "algorithm": "DH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 142], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [28, 28], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}
]}
```