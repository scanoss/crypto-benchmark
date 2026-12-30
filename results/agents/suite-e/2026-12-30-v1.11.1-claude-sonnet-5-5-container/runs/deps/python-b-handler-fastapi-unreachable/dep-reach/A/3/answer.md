In this application, only one cryptographic use is reachable from the entry point. It is the SHA-256 hash in `libb`. The other uses I found sit in dependency code that no call path from `main()` reaches.

**Reachable**
- `main.py` calls `liba.fingerprint`, which calls `libb.digest`. That function runs `hashlib.sha256(data).digest()` at `libb/__init__.py:5`.

**Unreachable**
- **`httpx2` and `httpcore2` TLS contexts:** `TestClient` passes its own in-process transport to `httpx2.Client`, so `create_ssl_context` never runs. Environment proxies are also off when a transport is given. This covers the `ssl.SSLContext`, `create_default_context` and `load_cert_chain` calls in `httpx2/_config.py`, `httpcore2/_ssl.py` and `httpcore2/_backends/sync.py`.
- **`httpx2/_auth.py`:** The SHA-1 digest-auth nonce is only used if digest authentication is requested, and the app never does.
- **`uvicorn/config.py`:** `uvicorn.run` is reachable with `serve`. But `create_ssl_context` is only called when a certificate file is configured, and none is.
- **`truststore` and `anyio/streams/tls.py`:** The TLS code is not called. The `truststore` startup check in `__init__.py` runs only on non-CPython interpreters before 3.13.
- **`starlette/responses.py`:** The MD5 etag is in `FileResponse`, which the app doesn't use.

I left out `os.urandom` and `secrets.token_bytes` (httpx2 multipart boundaries and websocket keys) and `secrets.compare_digest` (pydantic). I also left out `liba/__init__.py`, which has no crypto call of its own.

```json
{"claims": [
{"component": "cbench-handler-fastapi-libb", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [131, 131], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [134, 134], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [55, 55], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [66, 66], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [68, 68], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [22, 22], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [24, 24], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [26, 26], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [39, 39], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_backends/sync.py", "lines": [45, 45], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_backends/sync.py", "lines": [163, 163], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [157, 157], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [427, 427], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/__init__.py", "lines": [17, 20], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [86, 86], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [134, 134], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [174, 174], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [189, 189], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [199, 199], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_openssl.py", "lines": [45, 45], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"}
]}
```