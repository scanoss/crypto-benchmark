I found no cryptography in the dependencies that the entry point reaches. I did find five uses in dependency code, and all five are unreachable.

The entry point is `app/main.py`. It registers one route, `/health`, which only returns "ok". The `fingerprint()` handler is defined but never registered. The `/fingerprint?data=hello` request that `main()` sends in process therefore gets a 404, and nothing runs the hash. `uvicorn.run` is started without any certificate arguments.

- **`libb/libb/__init__.py` line 5:** `hashlib.sha256` in `libb.digest`. It is called only through `liba.fingerprint`, which is called only by the unregistered `fingerprint()` handler. This is the only hash path that comes from the application. The `libb` copy installed in `venv/lib/python3.12/site-packages/libb/__init__.py` has the same call on line 5. I report the source tree and not the installed copy.
- **`starlette/responses.py` line 340:** an MD5 ETag, used only by `FileResponse`. The application doesn't use `FileResponse`.
- **`httpx2/_auth.py` line 300:** SHA-1 for the client nonce in digest authentication. The test client uses no digest auth.
- **`uvicorn/config.py` lines 129–134:** the TLS context built from a certificate chain. This runs only if `ssl_certfile` or a factory is configured, and the application sets neither.
- **`httpx2/_config.py` lines 35–37, 54–55:** `create_ssl_context`. Starlette's `TestClient` passes its own transport, so `httpx2` never builds its default `HTTPTransport`. That transport is the only place that calls `create_ssl_context` in this setup.

I counted every `secrets` or `urandom` call only as random-number generation, not as a cryptographic use. I left out `httpx2/websockets` for that reason. I also left out the `truststore`, `anyio` and `httpcore2` TLS code, because it is only reached from clients that open TLS connections, and the application never does.

I could not run any commands, so this comes from reading the code and not from running the application.

```json
{"claims": [
{"component": "libb", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 134], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [35, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```