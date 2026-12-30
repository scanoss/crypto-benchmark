Only one cryptographic use in the dependencies is reachable from the entry point: `hashlib.sha256` in `libb`. I read the code and searched the installed packages with grep. I did not run the application or build a call graph.

**Reachable.** `app/main.py` routes `/fingerprint` to `liba.fingerprint`. That calls `libb.digest`, which calls `hashlib.sha256`. The default no-argument run reaches it through `TestClient(app).get("/fingerprint?data=hello")`. The `serve` mode reaches it the same way.

**Unreachable.** None of the other uses is on a path from the entry point.
- **starlette:** `FileResponse` computes an MD5 ETag at `starlette/responses.py:340`. The app only returns `PlainTextResponse`.
- **httpx2:** digest authentication (`_auth.py:244-246` picks a hash by name, `_auth.py:300` is SHA-1) is never used. The TLS context code in `_config.py` is not reached either. Starlette's `TestClient` passes its own in-process transport, so httpx2 never builds the default HTTP transport that would create a TLS context.
- **httpcore2:** the TLS setup in `_ssl.py` and the `wrap_bio`/`wrap_socket` calls in `_backends/sync.py` sit behind that same transport, so nothing calls them.
- **anyio:** the TLS stream setup in `streams/tls.py` is never called.
- **uvicorn:** `config.py:129` builds a TLS context, but only when the user supplies a certificate. The app calls `uvicorn.run` with no certificate.
- **truststore:** `_api.py:86` wraps an `SSLContext`. Nothing in the app imports truststore, and the only package that would use it (httpcore2) never reaches it.

I left out `secrets.token_bytes` (websocket key and ping payload) and `os.urandom`. They only generate random bytes, which I did not count as a cryptographic operation under your definition.

```json
{"claims": [
{"component": "cbench-handler-fastapi-libb", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [244, 246], "algorithm": "unknown", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [55, 55], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [22, 22], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [24, 24], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [26, 26], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_backends/sync.py", "lines": [45, 45], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_backends/sync.py", "lines": [163, 163], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [157, 157], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [427, 427], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [86, 86], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```