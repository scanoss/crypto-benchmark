**The repository is not ready for post-quantum cryptography, though the exposure is small.** The only quantum-vulnerable public-key use I found is TLS, through Python's `ssl` module. The scanner found no RSA, ECDSA, Ed25519, DH or ECDH calls, and no certificate or key parsing through a crypto library. I also grepped the source for those names and for the `cryptography`, `Crypto` and `paramiko` imports, and found none.

TLS key exchange and certificate signatures are quantum-vulnerable. The code doesn't fix a specific algorithm, and the negotiated algorithm depends on the OpenSSL build and the peer.

**Production code (`yt_dlp`)**
- `yt_dlp/networking/_helper.py:110` creates the client TLS context.
- `yt_dlp/networking/_helper.py:140-141` restricts the ciphers to `ECDH+…` and `DHE+…` suites. Both key exchanges are quantum-vulnerable. The call is only reached on some code paths, and I did not check which.
- `yt_dlp/networking/_urllib.py:188` wraps a socket in TLS.

The rest of the production TLS code, such as the context at `yt_dlp/networking/_helper.py:110`, is covered above. I did not list the cipher and version settings (`_helper.py:125`, `:142`) or the `websockets` connect call (`_websockets.py:159-172`) as separate claims.

**Test code**
- `test/test_websockets.py:97`, `:109` and `:119` create TLS server contexts.
- `test/test_http_proxy.py:110-115` wraps a TLS session with `wrap_bio`.
- `test/test_http_proxy.py:135` and `:186`, `test/test_networking.py:310`, `:338`, `:356`, `:381` and `:795`, and `test/test_networking_utils.py:92`, `:94`, `:98` and `:100` create more TLS contexts. The scanner marks all of these as unreachable.

The other cryptography in the project is not broken by a quantum computer. That covers AES, SHA-1, SHA-256, MD5 and HMAC. MD5 and SHA-1 are weak for other reasons, but that is outside your question.

For migration, TLS is handled by the system's OpenSSL, not by this code. The practical step is to run on an OpenSSL version that supports hybrid post-quantum key exchange. The fixed `ECDH`/`DHE` cipher string at `_helper.py:140` is the one place that may need a change.

```json
{"claims": [
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [140, 141], "algorithm": "ECDH", "what": "protocol", "verdict": ""},
{"component": "", "file": "yt_dlp/networking/_urllib.py", "lines": [188, 188], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_websockets.py", "lines": [97, 97], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_websockets.py", "lines": [109, 109], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_websockets.py", "lines": [119, 119], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_http_proxy.py", "lines": [110, 115], "algorithm": "unknown", "what": "protocol", "verdict": ""},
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
{"component": "", "file": "test/test_networking_utils.py", "lines": [100, 100], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```