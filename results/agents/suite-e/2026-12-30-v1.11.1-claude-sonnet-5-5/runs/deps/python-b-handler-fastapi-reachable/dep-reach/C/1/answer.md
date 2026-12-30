Only one cryptographic use in the dependencies is reachable from the entry point. It is the SHA-256 hash in `libb`. The 25 uses I list as unreachable are ones I could not connect to the entry point. I read `app/main.py` and the call sites in the dependencies. I did not run the application.

**Reachable**
- `main()` serves `/fingerprint`, which calls `liba.fingerprint`, then `libb.digest`, then `hashlib.sha256` in `libb/__init__.py` line 5.

**Unreachable**
- **uvicorn:** `main.py` calls `uvicorn.run(app, host=..., port=...)` with no certificate or key arguments. `Config.is_ssl` is therefore false and `create_ssl_context` never runs. That makes the `ssl.SSLContext`, `load_cert_chain`, `load_verify_locations`, `set_ciphers` and `set_alpn_protocols` calls in `uvicorn/config.py` unreachable. The `ssl.PROTOCOL_TLS_SERVER` assignment at line 79 is a constant, not a use, so I left it out.
- **httpx2 client setup:** Without `serve`, the app uses `TestClient`, which passes its own in-process transport to the httpx2 client. The default HTTP transport is not created, so `create_ssl_context` is not called and neither are the `_config.py` TLS and certificate calls. The proxy transport path is not taken either.
- **httpx2 other:** The digest-auth hash and random value in `_auth.py`, the multipart boundary in `_multipart.py`, and the websocket random values are never called.
- **httpcore2, truststore, anyio:** The TLS code in these packages only runs for a real network connection, which the app never opens.
- **starlette:** The MD5 ETag in `FileResponse` and the multipart boundary in `responses.py` are not used, because the app only returns `PlainTextResponse`.

```json
{"claims": [
{"component": "pkg:pypi/cbench-handler-fastapi-libb@1.0.0", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [131, 131], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [134, 134], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [138, 138], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_auth.py", "lines": [298, 298], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [55, 55], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [66, 66], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [68, 68], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_multipart.py", "lines": [225, 225], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/websockets/_api.py", "lines": [1173, 1173], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/websockets/_ping.py", "lines": [11, 11], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_backends/sync.py", "lines": [45, 49], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [22, 22], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [24, 24], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [26, 26], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [39, 39], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/anyio@4.16.0", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/anyio@4.16.0", "file": "anyio/streams/tls.py", "lines": [157, 162], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/anyio@4.16.0", "file": "anyio/streams/tls.py", "lines": [427, 429], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/starlette@1.10.0", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/starlette@1.10.0", "file": "starlette/responses.py", "lines": [467, 467], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/truststore@0.10.5", "file": "truststore/__init__.py", "lines": [17, 20], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/truststore@0.10.5", "file": "truststore/_api.py", "lines": [85, 85], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```