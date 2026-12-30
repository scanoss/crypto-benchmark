Only one cryptographic use in the dependencies is reachable from the entry point. It is the creation of a TLS client context. I read the source and did not run the application.

**Entry point.** `app/main.py` registers a single route, `/health`. Without `serve` it makes one in-process request with `TestClient(app).get("/fingerprint?data=hello")`.

- **Why it is the one reachable use.** `TestClient` subclasses the `httpx2` client. Building it creates a transport with `verify=True`. That calls `create_ssl_context`, then `httpcore2.default_ssl_context`, which creates an `ssl.SSLContext` and calls `load_verify_locations`.
- **Why the `liba`/`libb` hash is unreachable.** The `/fingerprint` route is never registered, so the request returns 404. The recorded run output in `run.txt` shows that 404. `liba.fingerprint` and its call to `libb.digest` (SHA-256) are therefore never called.
- **What else is unreachable.**
  - `uvicorn` builds an SSL context only when certificate files are configured, and none are.
  - The `httpx2` digest-auth SHA-1 is never used.
  - The `starlette` MD5 ETag is only in `FileResponse`.
  - The `anyio` TLS streams, the `httpcore2` socket wrapping and the `truststore` context are never used here.
  - On Linux, `httpcore2` uses plain `ssl` rather than `truststore`.
- **Not covered.** `ssl.create_default_context` at `httpcore2/_ssl.py` lines 22 and 24 runs only if `SSL_CERT_FILE` or `SSL_CERT_DIR` is set. I assumed neither is set, and I did not list those lines. Calls to `os.urandom` and `secrets.token_bytes` are not listed.

```json
{"claims": [
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "reachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [39, 39], "algorithm": "unknown", "what": "certificate", "verdict": "reachable"},
{"component": "cbench-handler-fastapi-libb", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [131, 131], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [134, 134], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [66, 68], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [157, 157], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [427, 427], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_backends/sync.py", "lines": [163, 163], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [86, 86], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```