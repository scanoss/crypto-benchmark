The application's only reachable path is `main()` in `app/main.py`. It builds a FastAPI app with a single `/health` route and either runs uvicorn on `serve` or makes one in-process `TestClient` request. I found no cryptographic use in any dependency that this path runs.

- **`liba` and `libb`:** the only SHA-256 call is `hashlib.sha256` in `libb`. `liba.fingerprint` calls it, but the only caller is the app's `fingerprint()` handler. That handler is never registered as a route and never called, so the call is unreachable.
- **`httpx2`:** `TestClient` passes its own transport, so `httpx2` never builds its default HTTP transport or a TLS context. The SHA-1 digest-auth nonce and the TLS context setup in `httpx2` and `httpcore2` are unreachable.
- **`uvicorn`:** `uvicorn.run` is called without any `ssl_*` options, so its TLS context code never runs.
- **`starlette`:** the MD5 ETag is only computed in `FileResponse`, which the app doesn't use.
- **`anyio`:** the TLS stream code is not used.
- **`truststore`:** `SSLContext` is only constructed on Windows and macOS. On Linux with CPython, `truststore`'s import-time TLS check is skipped.

I did not run the application; reachability comes from reading the code.

I did not list `os.urandom` or `secrets` calls (nonce and boundary generation) as uses. I did not list the Windows and macOS certificate-verification code in `truststore/_windows.py` and `truststore/_macos.py`. That code is never reached on this Linux install.

Line numbers for `libb` are in its own file. For the others they come from grep output.

```json
{"claims": [
{"component": "libb", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "TLS", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [54, 55], "algorithm": "TLS", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [22, 22], "algorithm": "TLS", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [24, 24], "algorithm": "TLS", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [26, 26], "algorithm": "TLS", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "TLS", "what": "protocol", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "TLS", "what": "protocol", "verdict": "unreachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "TLS", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [427, 427], "algorithm": "TLS", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [86, 86], "algorithm": "TLS", "what": "protocol", "verdict": "unreachable"}
]}
```