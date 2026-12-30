None of the dependency cryptography I found is reachable from the entry point, `app/main.py`.

**Why nothing is reachable**
- **`/fingerprint` route:** `main()` registers only `/health`. `TestClient(app).get("/fingerprint?...")` therefore gets a 404. The `fingerprint()` handler in `app/main.py` is never registered. The chain `liba.fingerprint` → `libb.digest` → `hashlib.sha256` is dead code from the entry point.
- **`TestClient`:** `starlette.testclient.TestClient` passes its own `_TestClientTransport` into `httpx2.Client`. `Client._init_transport` returns that transport as given. `allow_env_proxies` is false, so no `HTTPTransport` is built. `create_ssl_context` and `httpcore2.default_ssl_context` are never called.
- **`uvicorn.run`:** This only runs with the `serve` argument. `main()` passes no `ssl_certfile`, so `Config.is_ssl` is false and `create_ssl_context` is skipped.
- **Library paths:**
  - Starlette's MD5 ETag is in `FileResponse`, which the app doesn't use.
  - httpx2's SHA-1 is in digest auth, which the app doesn't use.
  - The `secrets` calls are in the httpx2 websocket client, which the app doesn't use.
  - anyio's TLS stream is not used either.

I traced reachability by reading the code and did not run the app. I left out `secrets.compare_digest` in pydantic, which compares secret values and is not a cryptographic operation under your definition.

```json
{"claims": [
{"component": "libb", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [37, 39], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [54, 55], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [66, 68], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/websockets/_api.py", "lines": [1173, 1173], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/websockets/_ping.py", "lines": [11, 11], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [22, 22], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [24, 24], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [26, 26], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [28, 39], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 131], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [427, 429], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```