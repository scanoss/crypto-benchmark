None of the cryptography in the dependencies is reachable from the entry point, `app/main.py`. I read that file and grepped the installed packages in `venv/.../site-packages` for crypto calls. I did not run anything, and I traced reachability by reading the code.

- **The one route is `/health`.** `main()` registers only `/health`, which returns plain text. The `fingerprint()` handler is defined, but nothing registers it. In the default path, `TestClient(app).get("/fingerprint?data=hello")` therefore gets a 404.
- **`libb` never runs.** The chain `liba.fingerprint` → `libb.digest` → `hashlib.sha256` is the only dependency crypto the app was written to use. `libb/__init__.py` line 5 is unreachable because that handler is never called.
- **`uvicorn` TLS is off.** `uvicorn.run(app, host=..., port=...)` sets no certificate or key, so `config.py:129` (`ssl.SSLContext`) is never reached.
- **`httpx2` and `httpcore2` TLS are not built.** `TestClient` passes its own in-process transport, so the default transport that creates SSL contexts is never made. That leaves `httpcore2/_ssl.py`, `httpx2/_config.py` and the `truststore` calls unreachable. The `anyio` TLS stream code is unreachable for the same reason.
- **Other `httpx2` code is not called.** The digest-auth SHA-1 (`_auth.py:300`) is not called because the app uses no digest auth. I did not list the `os.urandom` and `secrets.token_bytes` calls in `httpx2` as uses. They only produce random bytes.
- **`starlette` MD5 is not called.** The MD5 ETag in `responses.py:340` belongs to `FileResponse`, and the app only returns `PlainTextResponse`.
- **`pydantic` is not a crypto use.** Its `secrets.compare_digest` calls compare secret values and are not hashing or encryption.

```json
{"claims": [
{"component": "libb", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [22, 22], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [24, 24], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [26, 26], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [54, 55], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [427, 429], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/__init__.py", "lines": [17, 17], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [86, 86], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```