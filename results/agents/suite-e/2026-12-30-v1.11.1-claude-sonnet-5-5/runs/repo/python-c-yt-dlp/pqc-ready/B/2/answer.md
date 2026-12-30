I'm summarizing what the inventory showed. The scanner found no direct use of RSA, ECDSA, ECDH, DH or Ed25519 in this repository. What it did find is TLS use through Python's `ssl` module, and that is where the quantum-vulnerable public-key cryptography sits.

**Answer: partly ready, and nothing has been migrated.**
- The code never calls a public-key primitive itself. The TLS library negotiates the key exchange and certificate signatures.
- Those TLS sessions use classical ECDHE/DHE key exchange and certificate signatures. A quantum computer breaks both.
- Nothing in the code selects a post-quantum or hybrid group.
- `yt_dlp/networking/_helper.py:140-141` restricts the cipher list to `ECDH+…` and `DHE+AES`. That ties the client to classical key exchange.
- The rest of the inventory is symmetric or hash-based: AES, HMAC, MD5, SHA-1, SHA-256 and random-number generation. Quantum computers don't break these in the same way, so I left them out.
- The unreachable `secrets.randbelow` at `yt_dlp/utils/_utils.py:4452` builds padding bytes. I didn't see the surrounding RSA call, so I haven't reported it.

**Production code (reachable)**
- `yt_dlp/networking/_helper.py:110`: the client TLS context.
- `yt_dlp/networking/_helper.py:140-141`: the ECDH/DHE cipher restriction.
- `yt_dlp/networking/_helper.py:146-148`: loading a client certificate and key for mutual TLS.
- The same file loads CA certificates at lines 25, 28 and 50, for certificate verification.
- `yt_dlp/networking/_websockets.py:159-172`: a secure websocket connection. The scanner marks it unreachable.

**Test code**
- `test/test_websockets.py:97`, `:109` and `:119`: TLS server contexts. The certificate loads are at lines 98, 111-112 and 122.
- `test/test_http_proxy.py:110-115`: a TLS session over memory buffers. The server contexts at lines 135 and 186 are unreachable.
- `test/test_networking.py:310`, `:338`, `:356`, `:381` and `:795`: TLS server contexts. The scanner marks all of them unreachable.
- `test/test_networking_utils.py:92-100`: client contexts. The scanner marks them unreachable.

I listed only the calls that open a TLS context or session, plus the main certificate loads. I left out the settings made after a context exists, such as `set_ciphers` and `minimum_version`, except for the cipher restriction in `_helper.py`.

```json
{"claims": [
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [140, 141], "algorithm": "ECDH", "what": "key-exchange", "verdict": ""},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [146, 148], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [25, 25], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [28, 28], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [50, 50], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "", "file": "yt_dlp/networking/_websockets.py", "lines": [159, 172], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_websockets.py", "lines": [97, 98], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_websockets.py", "lines": [109, 112], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_websockets.py", "lines": [119, 122], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_http_proxy.py", "lines": [110, 115], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_http_proxy.py", "lines": [135, 136], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_http_proxy.py", "lines": [186, 187], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking.py", "lines": [310, 312], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking.py", "lines": [338, 339], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking.py", "lines": [356, 360], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking.py", "lines": [381, 385], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking.py", "lines": [795, 799], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_networking_utils.py", "lines": [92, 100], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```