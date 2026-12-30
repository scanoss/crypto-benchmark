The application reaches one cryptographic use in its dependencies: SHA-256 in `libb`. I found 12 other uses that no call path from the entry point runs.

**How the reachable one is hit.** `app/main.py` registers `/fingerprint`. That handler calls `liba.fingerprint`, which calls `libb.digest`, which calls `hashlib.sha256`. Both entry paths run it: `serve` (a request to `/fingerprint`) and the default one-shot `TestClient` request to `/fingerprint?data=hello`. The default run prints a SHA-256 hex digest, which matches `run.txt`.

**Why the rest are unreachable.**
- **TLS in `httpx2` and `httpcore2`:** `TestClient` passes its own in-process transport to the `httpx2` client. No TLS context is built unless a proxy is configured through the environment. That is the one assumption in this list.
- **Digest auth and WebSocket code in `httpx2`:** the app uses neither, so the SHA-1 and MD5/SHA digest calls and the WebSocket key and ping-ID calls (`secrets.token_bytes`) never run.
- **`uvicorn` TLS:** `uvicorn.run` is called without any certificate settings, so the TLS context is never created.
- **`starlette` ETag:** the MD5 ETag is only used for `FileResponse`, which the app does not use.
- **`anyio` TLS:** the default context is only built for TLS streams, which the app does not open.

I did not list `truststore` separately. Its `SSLContext` is only constructed on Windows and macOS, and the `ssl` calls elsewhere in its files are type annotations and context configuration, not calls that create one. It is also not reached here.

I found these by searching the installed packages for hashing, MAC and TLS calls. I traced the reachable path by hand, and I did not run the application.

```json
{"claims": [
{"component": "libb", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [244, 246], "algorithm": "unknown", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [35, 35], "algorithm": "TLS", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "TLS", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [54, 55], "algorithm": "TLS", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/websockets/_api.py", "lines": [1173, 1173], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/websockets/_ping.py", "lines": [11, 11], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [22, 28], "algorithm": "TLS", "what": "protocol", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 131], "algorithm": "TLS", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "TLS", "what": "protocol", "verdict": "unreachable"}
]}
```