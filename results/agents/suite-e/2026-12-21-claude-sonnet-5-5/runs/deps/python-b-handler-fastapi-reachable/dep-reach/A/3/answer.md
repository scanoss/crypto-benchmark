Only one cryptographic use in the dependencies is reachable from `app/main.py`: SHA-256 in `libb`. I didn't run anything. I read the source files and searched the installed packages for crypto calls.

**Reachable**
- The entry point is `app/main.py`. `main()` registers `/fingerprint`, and that route calls `liba.fingerprint()`.
- `liba.fingerprint()` calls `libb.digest()`, which calls `hashlib.sha256(data).digest()`.
- That call is in `libb/__init__.py`, line 5, in the installed copy under `venv/lib/python3.12/site-packages/`. The `libb/libb/__init__.py` source file has the same call.
- Both the `serve` path and the in-process `TestClient` path reach it.

**Unreachable**
- **`httpx2` digest auth (`_auth.py:300`):** SHA-1 for the client nonce. The app never sets `DigestAuth`.
- **`starlette` `FileResponse` ETag (`responses.py:340`):** MD5. The app only returns `PlainTextResponse`.
- **`httpx2` and `httpcore2` TLS contexts:**
  - These are `create_ssl_context` in `httpx2/_config.py` and `default_ssl_context` in `httpcore2/_ssl.py`.
  - `TestClient` passes its own in-process transport to `httpx2.Client`. That skips `HTTPTransport`, which is where `create_ssl_context` is called.
  - With a custom transport, proxies from the environment are also not used. No TLS context is created.
- **`uvicorn` TLS (`config.py:129`):** this builds a context only when `ssl_certfile` is set. The app calls `uvicorn.run` without it.
- **`anyio` TLS (`streams/tls.py`):** nothing in the app's path calls it.

Searching only for calls with a cryptographic or TLS name could miss other uses. I also didn't list `secrets.token_bytes` in `httpx2/websockets` or `os.urandom` in `_auth.py`, because they are random-number calls, not the operations the task defines.

```json
{"claims": [
{"component": "libb", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [54, 55], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [22, 22], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [24, 24], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [26, 26], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [427, 429], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```