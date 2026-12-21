I audited the project from the inventory only. I did not open any source file, and I haven't changed anything. The scanner found no direct key-exchange, signature or key-generation calls. The project's public-key use is all Python `ssl` TLS code, and its other crypto is hashing, HMAC, PBKDF2 and random numbers, which this audit doesn't cover.

**Findings**
- **Runtime TLS client:** `yt_dlp/networking/_helper.py`, in `make_ssl_context`, is the only reachable public-key code.
  - It creates a `PROTOCOL_TLS_CLIENT` context (line 110).
  - It sets a cipher string (lines 140-141) of `ECDH+AESGCM:ECDH+CHACHA20:ECDH+AES:DHE+AES`. That allows ECDH and DHE key exchange on any curve or group the library offers.
  - It sets a minimum of TLS 1.2 (line 142).
  - It loads an optional client certificate with `load_cert_chain` (lines 146-148).
- **Test certificates:** The test files call `load_cert_chain`, `load_verify_locations` and `load_default_certs`. The scanner marks all of them unreachable.
  - No call fixes the key type. The certificate algorithm comes from the PEM file (for example `testcert.pem`), and I did not read those files.
  - Three test servers deliberately weaken TLS: TLS 1.2 maximum with the cipher string `SHA1:AESCCM:aDSS:eNULL:aNULL`. These are at `test/test_networking.py` lines 356-360 and 381-385, and `test/test_websockets.py` lines 119-122. `aDSS` means DSA certificates.

**Verdicts**
- I set every claim to "flagged". The code never pins P-384, RSA-3072, ML-KEM or ML-DSA, so none can be shown to be allowed.
- Nothing is post-quantum. TLS key exchange here is classical ECDH/DHE.
- The test-certificate claims are flagged as "unknown", because the key type is unproven.
- I left out the plain `ssl.SSLContext` constructors and `wrap_socket` calls in tests, which fix no algorithm. I also left out hash, HMAC and random-number findings.

**Plan (nothing executed yet)**
1. Read the PEM fixtures in `test/` (`testcert.pem` and the certificates behind `certfn` and `cacertfn`) and record their key types.
2. In `make_ssl_context`, restrict the key-exchange groups to P-384 and, when available, a hybrid ML-KEM group. Today the cipher string allows any ECDH curve and any DHE group.
3. Decide whether the client-certificate path should accept only RSA-3072, P-384 or ML-DSA keys.
4. Regenerate the test certificates as P-384 or RSA-3072. Keep the intentionally weak DSA/SHA1 test cases, but label them as legacy-compatibility tests.
5. Track ML-KEM and ML-DSA support in Python's `ssl` and OpenSSL before changing the runtime behaviour.

```json
{"claims": [
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [140, 141], "algorithm": "ECDH", "what": "key-exchange", "verdict": "flagged"},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_http_proxy.py", "lines": [136, 136], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_http_proxy.py", "lines": [187, 187], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_networking.py", "lines": [311, 311], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_networking.py", "lines": [359, 359], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_networking.py", "lines": [384, 384], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_networking.py", "lines": [797, 797], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_networking.py", "lines": [798, 798], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_networking_utils.py", "lines": [93, 93], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_networking_utils.py", "lines": [99, 99], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_websockets.py", "lines": [98, 98], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_websockets.py", "lines": [111, 111], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_websockets.py", "lines": [112, 112], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "test/test_websockets.py", "lines": [122, 122], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```