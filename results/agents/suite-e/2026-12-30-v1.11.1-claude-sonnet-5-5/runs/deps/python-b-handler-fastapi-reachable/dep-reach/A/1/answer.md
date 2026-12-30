Only one cryptographic use in the dependencies is reachable from the entry point. It is the SHA-256 hash in `libb`.

**Reachable**
- `app/main.py` calls `liba.fingerprint()`, which calls `libb.digest()`. That runs `hashlib.sha256(data).digest()` at `libb/__init__.py` line 5. The `/fingerprint` route in `main()` reaches it. `main()` runs it either through the in-process `TestClient` request or through `uvicorn` when you pass `serve`.

**Unreachable**
- **`starlette/responses.py:340`:** an MD5 ETag in `FileResponse`. The app never returns a `FileResponse`.
- **`httpx2/_auth.py:300`:** SHA-1 in digest authentication. The app uses no auth.
- **`httpx2/_config.py` (lines 37, 54, 55) and `httpcore2/_ssl.py` (lines 22, 24, 26, 28):** TLS client contexts. `TestClient` passes its own in-process transport to `httpx2.Client`. So no `HTTPTransport` is built and no TLS context is created.
- **`uvicorn/config.py:129`:** a server TLS context. It is only built when `ssl_certfile` is configured, and the app never sets it.
- **`anyio/streams/tls.py` (lines 136, 427):** TLS stream wrappers that the app never opens.

I left `truststore/__init__.py:17` out. It sits in a branch that runs only on non-CPython runtimes, and the environment uses CPython.

I couldn't run commands in this environment (Bash was denied). I judged reachability by reading the source with the file tools, not by running or tracing the app.

```json
{"claims": [
{"component": "libb", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [55, 55], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [22, 22], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [24, 24], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [26, 26], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [427, 429], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```