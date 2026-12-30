**No, the repository is not ready, but the quantum-vulnerable exposure the scanner found is small.** The scanner found no direct use of RSA, ECDSA, Ed25519, DH, ECDH or any other public-key algorithm. All 143 findings are in the project's own code.

- **Symmetric and hash uses:** AES, MD5, SHA-1, SHA-256, SHA-512, SHA3-512 and HMAC. A quantum computer does not break these in the way it breaks public-key schemes, and the scanner marks them not applicable.
- **Random number generation:** `secrets` and `os.urandom` calls, which are not public-key.
- **Windows DPAPI:** one call to `CryptUnprotectData` in `yt_dlp/cookies.py` at line 1089, which is not public-key.
- **TLS:** the only public-key exposure. It is indirect, because the code opens TLS contexts and the TLS library negotiates the key exchange and signatures. The call does not fix an algorithm, so I report it as "unknown".
  - **Production code:** `make_ssl_context` in `yt_dlp/networking/_helper.py` creates a client context at line 110. It limits the cipher list to ECDH/DHE suites (lines 140–141) and sets a TLS 1.2 minimum (line 142). Those ECDH and DHE exchanges are breakable by a quantum computer.
  - **Certificate loading in production code:** it loads certificate chains and verification locations at lines 25, 28, 50 and 146–148 of the same file. These are certificate handling, not a separate algorithm choice, so I did not list them as claims.
  - **Test code:** TLS server contexts in `test/test_websockets.py` at lines 97, 109 and 119 are reachable. Others in `test/test_networking.py`, `test/test_http_proxy.py` and `test/test_networking_utils.py` are unreachable, and I left them out.
  - **Websocket client:** `yt_dlp/networking/_websockets.py` at lines 159–172 passes the TLS context to a websocket connection. It is unreachable, and I left it out.

To become post-quantum ready, the project depends on its TLS library, here Python's `ssl` module and the OpenSSL behind it, supporting hybrid post-quantum key exchange. The code has no key generation, signing or key-agreement calls of its own to replace.

```json
{"claims": [
{"component": "", "file": "yt_dlp/networking/_helper.py", "lines": [110, 110], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_websockets.py", "lines": [97, 97], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_websockets.py", "lines": [109, 109], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "test/test_websockets.py", "lines": [119, 119], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```