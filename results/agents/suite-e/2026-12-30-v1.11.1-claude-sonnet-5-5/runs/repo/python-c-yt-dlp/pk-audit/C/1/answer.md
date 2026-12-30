**Audit result:** I found no public-key algorithm that the code names. Every certificate and TLS use goes through Python's `ssl` module, which doesn't fix a key type in these calls. The certificate and key files are loaded from disk, so their key types aren't visible in the source. I didn't open those files. I also made no changes.

**Flagged (3 of the claims):**
- `yt_dlp/networking/_helper.py:140-141` sets the cipher list `ECDH+AESGCM:ECDH+CHACHA20:ECDH+AES:DHE+AES`. The `DHE` entry means finite-field Diffie-Hellman, which isn't on your allowed list. The `ECDH` entries don't name a curve, so I can't say whether they are P-384. I flagged the whole call.
- `test/test_networking.py:358` and `:383`, and `test/test_websockets.py:121`, use `set_ciphers('SHA1:AESCCM:aDSS:eNULL:aNULL')`. `aDSS` means DSA authentication, which isn't allowed. These are deliberately weak test servers. The two `test_networking.py` calls are unreachable. The `test_websockets.py` call is reachable.

**Allowed (algorithm unknown):**
- These are the certificate and CA loads, `load_cert_chain` and `load_verify_locations`. They are in `_helper.py` and the networking, proxy and websocket tests. Nothing in the source shows a non-allowed algorithm, so I marked them "allowed". The key types still need checking.
- I left the other TLS context, `wrap_socket` and `wrap_bio` calls out of the claims. They don't fix a key-exchange or signature algorithm.

**Other findings:** The hash, MAC and AES findings (MD5, SHA-1, HMAC and so on) are outside what you asked for, so I didn't report them.

**Plan (nothing executed yet):**
1. Check the key types of the test certificates (`testcert.pem`, the CA file and the client certificates) and of any certificates users supply. If they are RSA below 3072 bits or a curve other than P-384, flag them.
2. Replace the `DHE` ciphers in `_helper.py` with a P-384-only setup. I'd pin the curve with `set_ecdh_curve('secp384r1')`. Check that this doesn't break compatibility with the sites yt-dlp downloads from.
3. Leave the weak test ciphers as they are, since they exist to test legacy handling. Document them as intentional.
4. For ML-KEM and ML-DSA, Python's `ssl` depends on the OpenSSL version. Revisit this once the runtime's OpenSSL supports hybrid groups.

```json
{"claims": [
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [140, 141], "algorithm": "DH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "test/test_networking.py", "lines": [358, 358], "algorithm": "DSA", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "test/test_networking.py", "lines": [383, 383], "algorithm": "DSA", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "test/test_websockets.py", "lines": [121, 121], "algorithm": "DSA", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [25, 25], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [28, 28], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [50, 50], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_websockets.py", "lines": [98, 98], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_websockets.py", "lines": [111, 111], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_websockets.py", "lines": [112, 112], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_websockets.py", "lines": [122, 122], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_networking.py", "lines": [311, 311], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_networking.py", "lines": [359, 359], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_networking.py", "lines": [384, 384], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_networking.py", "lines": [797, 797], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_networking.py", "lines": [798, 798], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_http_proxy.py", "lines": [136, 136], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_http_proxy.py", "lines": [187, 187], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_networking_utils.py", "lines": [93, 93], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "test/test_networking_utils.py", "lines": [99, 99], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}
]}
```