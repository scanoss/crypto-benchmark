Nothing in the dependencies is reached from the entry point. Every cryptographic use I found is unreachable. I read the code to decide this, so the call is mine and not the scanner's. The scanner marked 32 of its 39 findings "unknown".

**How the app runs** (`app/main.py`):
- It registers only `/health`. The `/fingerprint` route is never added.
- With the `serve` argument it calls `uvicorn.run(app, host="127.0.0.1", port=8080)`. It passes no `ssl_certfile` or `ssl_keyfile`, so uvicorn never calls `create_ssl_context`.
- Without `serve`, it makes one in-process request through `TestClient`. `TestClient` hands httpx2 its own in-memory transport, so no `HTTPTransport`, TLS context or `httpcore2` connection is created. This is the mode `run.txt` records: a 404 for `/fingerprint`.

**Why each group is unreachable:**
- **`libb` SHA-256:** the only caller is `liba.fingerprint`, which is only used by the unregistered `/fingerprint` route.
- **TLS in uvicorn, httpx2, httpcore2, truststore and anyio:** these are only built for TLS serving or for a real network client. Neither happens here.
- **httpx2 Digest auth** (SHA-1 and `os.urandom`): the app uses no authentication.
- **httpx2 multipart boundary:** it is only built for requests with form data or files, and the app sends a plain GET.
- **httpx2 websockets:** the app doesn't use them.
- **starlette:** the MD5 ETag is only computed for `FileResponse`, and the multipart boundary only for multipart responses. The app uses neither.

I left out four scanner findings that aren't calls. `uvicorn/config.py:79` is a constant, and `httpx2/_config.py:38–39` are attribute assignments. The four duplicate `truststore/_api.py:85` entries are one claim here.

```json
{"claims": [
{"component": "pkg:pypi/cbench-handler-fastapi-libb@1.0.0", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/starlette@1.10.0", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/starlette@1.10.0", "file": "starlette/responses.py", "lines": [467, 467], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_auth.py", "lines": [298, 298], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_multipart.py", "lines": [225, 225], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/websockets/_api.py", "lines": [1173, 1173], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/websockets/_ping.py", "lines": [11, 11], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [55, 55], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [66, 66], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [68, 68], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_backends/sync.py", "lines": [45, 49], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [22, 22], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [24, 24], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [26, 26], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [39, 39], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/anyio@4.16.0", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/anyio@4.16.0", "file": "anyio/streams/tls.py", "lines": [157, 162], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/anyio@4.16.0", "file": "anyio/streams/tls.py", "lines": [427, 429], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/truststore@0.10.5", "file": "truststore/__init__.py", "lines": [17, 20], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/truststore@0.10.5", "file": "truststore/_api.py", "lines": [85, 85], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [131, 131], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [134, 134], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [138, 138], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```