Only one cryptographic use in the dependencies is reachable from the entry point: SHA-256 in `libb`. I read the source in the venv and traced calls by hand. I did not execute anything.

**Reachable.** `app/main.py` serves `/fingerprint`, which calls `liba.fingerprint`, which calls `libb.digest`, which calls `hashlib.sha256` (`libb/__init__.py`, line 5).

**Unreachable.** `main()` builds a FastAPI app and either runs `uvicorn.run` on plain HTTP, with no `ssl_*` options, or calls `TestClient(app).get(...)`. `TestClient` passes its own in-process transport to the HTTP client, so `httpx2`'s default HTTPS transport, which builds the TLS context, is never created. Nothing else in the dependencies calls the following uses:
- **`httpx2/_config.py`** (TLS context setup). Lines 37, 54, 55, 66 and 68 are uses; the other TLS calls here are in `httpcore2/_ssl.py`, `anyio` and `truststore` below.
- **`httpx2/_auth.py`** (digest authentication hashing). Line 245 hashes with the algorithm the server names (MD5, SHA-1 or SHA-256), and line 300 is SHA-1.
- **`httpcore2`** (TLS setup and sessions). The TLS context calls are in `_ssl.py` lines 22, 24, 26, 28 and 39, and the TLS session calls are in `_backends/sync.py` lines 45 and 163.
- **`anyio/streams/tls.py`**. Lines 136, 157 and 427 open TLS contexts or sessions.
- **`uvicorn/config.py`**. Lines 129 to 134 build the server-side TLS context, which only happens when `ssl_*` options are set. `main()` sets none.
- **`starlette/responses.py`**. Line 340 computes an MD5 ETag in `FileResponse`, which the app does not use.
- **`truststore/__init__.py`**. Line 17 is import-time on non-CPython only, so it does not run here. I did not read `truststore/_api.py`, `_openssl.py` or the platform files in full.

I counted `httpcore2/_ssl.py` lines 22 to 28 as TLS-context creation and line 39 as loading the trust store. I counted `truststore/_api.py` line 86 as an `SSLContext` wrapper, so I included it as a TLS-context use.

```json
{"claims": [
{"component": "libb", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [245, 245], "algorithm": "unknown", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [54, 55], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [66, 68], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [22, 22], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [24, 24], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [26, 26], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [39, 39], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_backends/sync.py", "lines": [45, 47], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_backends/sync.py", "lines": [163, 163], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [157, 160], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [427, 429], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [131, 131], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [134, 134], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/__init__.py", "lines": [17, 20], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [86, 86], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```