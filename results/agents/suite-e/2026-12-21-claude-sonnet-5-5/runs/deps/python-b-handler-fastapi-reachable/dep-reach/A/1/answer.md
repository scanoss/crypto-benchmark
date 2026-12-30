Only one cryptographic use is reachable from the entry point: SHA-256 in `libb`. I found the other uses by searching the installed dependencies, but I didn't trace them with a call-graph tool. I couldn't run shell commands here, so the reachability calls come from reading `main.py` and the dependency code.

**Reachable**
- `app/main.py` calls `liba.fingerprint`, which calls `libb.digest`, which calls `hashlib.sha256` in `libb/__init__.py` line 5. This runs in both modes, with or without `serve`.

**Unreachable**
- `starlette/responses.py` line 340 computes an MD5 ETag for `FileResponse`. The app never serves files.
- `uvicorn/config.py` lines 129–131 build an SSL context and load a certificate chain. This only runs when `ssl_certfile` is set, and `main.py` calls `uvicorn.run` without SSL arguments.
- `httpx2/_config.py` line 37 and `httpcore2/_ssl.py` lines 22–28 create default SSL contexts. `TestClient` passes its own in-process transport, so `HTTPTransport` never creates a TLS context. No real connection is made.
- `httpx2/_auth.py` line 300 is a SHA-1 in digest authentication. The app sets no auth.
- `anyio/streams/tls.py` lines 136 and 427 create TLS contexts. They run only for TLS streams, which the app doesn't open.

I left out `secrets.token_bytes` in the `httpx2` websocket code and the `truststore` internals. The websocket call is random generation, which isn't one of the use categories, and the app doesn't use websockets. `truststore` only loads system trust roots and is used only through `httpcore2`'s default SSL context, which is also unreachable.

```json
{"claims": [
{"component": "libb", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 131], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [427, 429], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```