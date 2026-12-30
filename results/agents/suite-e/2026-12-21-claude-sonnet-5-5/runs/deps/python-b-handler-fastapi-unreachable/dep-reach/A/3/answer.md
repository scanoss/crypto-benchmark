Every cryptographic use I found in the dependencies is unreachable from the entry point. I read the code but did not run it, and I could not use the shell, so I searched with the file tools.

**Entry point (`app/main.py`).** It registers only `/health`, which returns plain text. `fingerprint()` is defined but never registered as a route and never called. The in-process `TestClient(app).get("/fingerprint?...")` therefore gets a 404. The chain `liba.fingerprint` → `libb.digest` → `hashlib.sha256` is never run.

**Other dependency uses and why they are not reached:**
- **`httpx2/_config.py:37`, `:54`, `:55`:** `create_ssl_context`, with `ssl.SSLContext` at line 37 and `ssl.create_default_context` at lines 54–55. It is called only when a default `HTTPTransport` is built. Starlette's `TestClient` passes its own in-process transport, so no default transport is built and no proxy transports are created.
- **`httpcore2/_ssl.py:22`, `:24`, `:26`, `:28`:** `default_ssl_context`, reached only through the `create_ssl_context` path above.
- **`uvicorn/config.py:129`:** TLS context creation, used only if an SSL key and certificate are configured. `uvicorn.run(app, host=..., port=...)` sets none, and the serve branch only runs with the `serve` argument.
- **`httpx2/_auth.py:300`:** SHA-1 in digest authentication, which this app never uses.
- **`starlette/responses.py:340`:** MD5 for the ETag in `FileResponse`, which this app never uses.
- **`anyio/streams/tls.py:136`, `:427`:** TLS stream wrappers, which this app never uses.
- **`truststore/_api.py:58`:** `truststore` is only reached through the unreachable `httpcore2` call at line 26.

I left out `pip` and `setuptools` in the venv, since they are not dependencies of the application. I also left out the random-byte calls (`os.urandom`, `secrets`). They do not perform one of the listed cryptographic operations.

```json
{"claims": [
{"component": "libb", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [55, 55], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [22, 22], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [24, 24], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [26, 26], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [427, 427], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [58, 58], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```