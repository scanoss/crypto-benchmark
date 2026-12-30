Only one cryptographic use in the dependencies is reachable from the entry point: the SHA-256 hash in `libb`. I read the source and traced calls by hand. I did not run the application.

**Reachable**
- `app/main.py` calls `liba.fingerprint`, which calls `libb.digest`. That runs `hashlib.sha256(data)` at `libb/__init__.py` line 5. Both the `serve` path and the one-request `TestClient` path go through it.

**Unreachable**
- **`uvicorn/config.py`, lines 129–131:** `create_ssl_context` builds a TLS server context. It is only called when `ssl_certfile`, `ssl_keyfile` or `ssl_context_factory` is set, and `main.py` passes none of them.
- **`httpx2/_config.py`, line 37:** `create_ssl_context` builds a TLS client context. `TestClient` gives `httpx.Client` its own in-process transport, and proxy detection is off when a transport is passed. So `HTTPTransport` is never built.
- **`httpcore2/_ssl.py`, line 28:** `default_ssl_context` is only reached through `HTTPTransport`, which is never built.
- **`httpcore2/_backends/sync.py`, line 163:** `wrap_socket` is only reached through a real connection, which never happens.
- **`httpx2/_auth.py`, line 300:** SHA-1 for the digest-auth nonce. The application never uses digest authentication.
- **`starlette/responses.py`, line 340:** an MD5 ETag in `FileResponse`. The application never builds a `FileResponse`.
- **`httpx2/websockets/_api.py`, line 1173:** `secrets.token_bytes` for the WebSocket key. The application never opens a WebSocket client.
- **`httpx2/websockets/_ping.py`, line 11:** `secrets.token_bytes` for a ping ID. The application never opens a WebSocket client.

I left out some lines. The `truststore` package only wraps the standard-library `ssl` module and is used only on Windows and macOS. The `secrets.compare_digest` calls in `pydantic` are comparisons, not cryptographic operations.

```json
{"claims": [
{"component": "cbench-handler-fastapi-libb", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 131], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_backends/sync.py", "lines": [163, 163], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/websockets/_api.py", "lines": [1173, 1173], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/websockets/_ping.py", "lines": [11, 11], "algorithm": "unknown", "what": "other", "verdict": "unreachable"}
]}
```