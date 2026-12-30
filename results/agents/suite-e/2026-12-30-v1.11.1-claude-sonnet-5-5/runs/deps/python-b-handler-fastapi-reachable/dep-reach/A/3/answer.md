Only one cryptographic use in the dependencies is reachable from the entry point: the SHA-256 call in `libb`. I found the rest by pattern search and judged them unreachable by reading the code. I did not read every one of those call sites in full.

**Reachable**
- `app/main.py` calls `liba.fingerprint`, which calls `libb.digest`. That runs `hashlib.sha256(data).digest()` at line 5 of `libb/__init__.py`. Both `serve` mode and the in-process `TestClient` request reach it.

**Unreachable**
- **TLS contexts in httpx2, httpcore2 and truststore:** `TestClient` passes its own in-process transport, so `create_ssl_context` is never called. Nothing else in the app opens a TLS connection. This is the least certain part. I did not open `httpx.Client.__init__`, so a proxy transport built from environment settings could still create a context.
- **uvicorn TLS (`config.py`):** the app calls `uvicorn.run` without `ssl_*` arguments, so no TLS context is created.
- **anyio `streams/tls.py`:** it is only used for TLS streams, which the app never opens.
- **starlette `responses.py` line 340:** MD5 for an ETag. It runs only for `FileResponse`, which the app doesn't use.
- **httpx2 `_auth.py`:** `DigestAuth` is never used.

I left out `os.urandom`, `secrets.token_bytes` and `compare_digest`. They are random or comparison helpers that don't match the use definition. I also left out the `pip` copy in the virtualenv, because it isn't in `requirements.txt`.

```json
{"claims": [
{"component": "libb", "file": "venv/lib/python3.12/site-packages/libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [252, 252], "algorithm": "unknown", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [54, 55], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [22, 24], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_backends/sync.py", "lines": [45, 45], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_backends/sync.py", "lines": [163, 163], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [157, 157], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [427, 427], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [134, 134], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [174, 174], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 134], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```