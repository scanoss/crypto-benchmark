Nothing in the dependencies runs from the entry point. The application's one dependency-level crypto path, `liba.fingerprint` → `libb.digest` (SHA-256), is never called. I only read the source and did not run the application, so this comes from tracing calls by hand.

**Why `libb.digest` is unreachable.** `main.py` registers only `/health`. It never registers `fingerprint`. The `/fingerprint?data=hello` request therefore returns 404, which matches the `404 {"detail":"Not Found"}` in `run.txt`.

**Why the TLS code is unreachable too.**
- In non-serve mode, `TestClient` passes its own in-process transport to `httpx2.Client`. `_init_transport` returns that transport straight away, so `create_ssl_context` is never called. That rules out the `httpx2` and `httpcore2` SSL contexts.
- In `serve` mode, `uvicorn.run` is started without `ssl_certfile` or `ssl_keyfile`, so uvicorn's `create_ssl_context` never runs.

**The other uses.**
- The digest-auth hashes in `httpx2/_auth.py` run only when digest authentication is used, and the application doesn't use it.
- The MD5 etag in `starlette/responses.py` is in `FileResponse`, which the application doesn't use.
- The `anyio` TLS stream contexts run only if TLS streams are opened.
- The `truststore` probe at import is guarded by `sys.implementation.name not in ("cpython", "pypy")`, which is false on CPython, so it is skipped.

I left out `secrets.token_bytes`, `os.urandom`, `uuid` and `random`, because they are random-number or ID generation rather than the operations in your definition.

```json
{"claims": [
{"component": "cbench-handler-fastapi-libb", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [244, 246], "algorithm": "unknown", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [55, 55], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [22, 22], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [24, 24], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [427, 429], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/__init__.py", "lines": [17, 17], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```