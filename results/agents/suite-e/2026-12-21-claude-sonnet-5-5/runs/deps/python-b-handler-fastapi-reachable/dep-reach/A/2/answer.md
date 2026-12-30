Only one cryptographic use in the dependencies is reachable from the entry point. It is the SHA-256 call in `libb`. I read the code and didn't run it. I also didn't trace every path to the end, so the "unreachable" verdicts below are my best judgement from partial tracing.

**Reachable**
- `app/main.py` calls `liba.fingerprint()`, which calls `libb.digest()`. That runs `hashlib.sha256(data).digest()` at `libb/libb/__init__.py:5`.

**Unreachable**
- **`starlette/responses.py:340`:** an MD5 ETag (`usedforsecurity=False`) in `FileResponse`. The app never uses `FileResponse`.
- **`httpx2/_auth.py:300`:** a SHA-1 client nonce for digest authentication. The app configures no digest auth.
- **`httpx2/_config.py:37`, `54` and `55`:** `ssl.SSLContext` and `create_default_context`. In `TestClient`, the transport is passed in, so `httpx2` should skip `create_ssl_context` (not fully confirmed). It would be reachable if `httpx2` builds a TLS context for the test client anyway.
- **`httpcore2/_ssl.py:22`, `24`, `26` and `28`:** TLS context creation. It is only used through the `httpx2` path above, which I judged not to run.
- **`uvicorn/config.py:129`:** the TLS context for `uvicorn.run`. It is only built when an `ssl_keyfile` or `ssl_certfile` is set, and `main.py` sets neither.
- **`anyio/streams/tls.py:136`, `157` and `427`:** TLS wrapping that only runs for TLS streams. The app opens none.
- **`truststore/_api.py:134` and `174`:** wraps sockets with the system trust store. It is only reached through the `httpcore2` TLS path.

I left out `secrets`/`os.urandom` calls and `base64`, because they aren't a cryptographic use as the task defines one. I didn't audit `pip`, which is in the venv but isn't a dependency of the app.

```json
{"claims": [
{"component": "libb", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [54, 55], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [22, 22], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [24, 24], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [26, 26], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [157, 157], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [427, 429], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [134, 134], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [174, 174], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```