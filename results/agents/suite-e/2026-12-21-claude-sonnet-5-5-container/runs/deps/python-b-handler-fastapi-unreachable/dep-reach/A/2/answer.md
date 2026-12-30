Only one cryptographic use in the dependencies is reachable from the entry point. It is the TLS client context that `TestClient` builds. The SHA-256 fingerprint code is never reached.

The entry point is `app/main.py`. It registers only `/health`. It calls `TestClient(app).get("/fingerprint?data=hello")` or, with `serve`, `uvicorn.run(app)`. The `fingerprint` handler is defined but never registered, so no request path reaches it.

**Reachable**
- `TestClient(app)` is an `httpx2.Client`. Its constructor builds a transport, which calls `create_ssl_context(verify=True)` and then `httpcore2.default_ssl_context`. That ends in `ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)` at `httpcore2/_ssl.py:28`. This is a TLS context creation.
- The same function can instead call `ssl.create_default_context` at lines 22 and 24. Those lines run only if `SSL_CERT_FILE` or `SSL_CERT_DIR` is set. I did not check the environment, so I count them as reachable.

**Unreachable**
- `liba/__init__.py:5` and `libb/__init__.py:10`: `liba.fingerprint` calls `libb.digest`, which computes SHA-256. Nothing registered ever calls `liba.fingerprint`.
- `starlette/responses.py:340`: MD5 for the `FileResponse` ETag. The app never serves a file.
- `httpx2/_auth.py:300`: SHA-1 in the client nonce for digest authentication. The app uses no authentication.
- `httpx2/_config.py:37`, `54`, `55`: TLS contexts for `verify=False` and for a string path. The app uses the default `verify=True`.
- `uvicorn/config.py:129`: the server TLS context. It is built only when `ssl_certfile` is set, and the app sets none.

Two things I left out of the claims. The `getattr(hashlib, ...)` at `httpx2/_auth.py:244` is a hash lookup, not a call that hashes. `truststore` creates a context only on Windows/macOS or alongside `requests`, and neither applies here.

```json
{"claims": [
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "reachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [22, 22], "algorithm": "unknown", "what": "protocol", "verdict": "reachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [24, 24], "algorithm": "unknown", "what": "protocol", "verdict": "reachable"},
{"component": "cbench-handler-fastapi-libb", "file": "libb/__init__.py", "lines": [10, 10], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [55, 55], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```