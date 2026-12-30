None of the dependency cryptography is reachable from the entry point. The only reachable crypto is none at all, so every use I found is "unreachable". I read the code and traced calls by hand; I did not run anything.

**Entry point (`app/main.py`).**
- `main()` builds a FastAPI app and registers only `/health`.
- With `serve` it calls `uvicorn.run(app, host="127.0.0.1", port=8080)`. Otherwise it sends one request through `TestClient`.
- `fingerprint()` is the only function that calls `liba.fingerprint`. It is never registered as a route and nothing else calls it. That is why `libb.digest` is unreachable, and why the run in `run.txt` returned `404 {"detail":"Not Found"}`.

**Why the TLS code is unreachable.**
- **`TestClient`:** it passes its own `_TestClientTransport` to the httpx2 client. httpx2 builds a TLS context only when it creates a real `HTTPTransport`, and that doesn't happen when a transport is supplied. So `httpx2/_config.py::create_ssl_context` and `httpcore2/_ssl.py` are never called.
- **Plain `uvicorn.run`:** it calls `create_ssl_context` only when a certificate or key is configured. None is.
- **Other modules:**
  - `anyio/streams/tls.py` is not used by this app.
  - `truststore` is imported only by `httpcore2/_ssl.py`, which is never reached.
  - The `starlette` MD5 call is in `FileResponse`, which the app doesn't use.
  - The `httpx2` SHA-1 call is in digest-auth client nonce generation, which the app doesn't use.

**Excluded.** I left out `os.urandom`, `secrets.token_bytes` and `secrets.compare_digest`, which are random numbers or comparisons, not the operations you defined as uses. The `liba` package has no crypto of its own.

```json
{"claims": [
{"component": "cbench-handler-fastapi-libb", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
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
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [131, 131], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [134, 134], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/__init__.py", "lines": [17, 17], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [86, 86], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [134, 134], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [174, 174], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_openssl.py", "lines": [45, 45], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"}
]}
```