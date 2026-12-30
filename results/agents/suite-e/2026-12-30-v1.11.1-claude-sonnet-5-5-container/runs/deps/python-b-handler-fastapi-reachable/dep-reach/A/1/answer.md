From the entry point `app/main.py`, only one dependency cryptographic call is reachable: SHA-256 in `libb`. Every other use in the dependencies is unreachable. I read the code and traced the calls by hand. I did not run anything.

**Reachable**
- `main()` serves `/fingerprint` through `liba.fingerprint`, which calls `libb.digest`. That runs `hashlib.sha256` (`libb/__init__.py`, line 5).

**Unreachable**
- **TLS contexts in `httpx2` and `httpcore2`:** The default run has no `serve` argument. It builds a `TestClient` with its own in-process transport. `httpx2.Client._init_transport` returns that transport directly, so `HTTPTransport` and `create_ssl_context` never run. Proxy lookup from the environment is also switched off when a transport is given. This covers:
  - the SSL context creation in `httpcore2/_ssl.py` and `httpx2/_config.py`;
  - the `wrap_bio` and `wrap_socket` calls in `httpcore2/_backends/sync.py`.
- **`httpx2` digest auth:** `httpx2/_auth.py` hashes with SHA-1 in its digest-auth client nonce. The app configures no auth.
- **`starlette` file ETag:** `starlette/responses.py` computes an MD5 ETag only in `FileResponse`, which the app doesn't use.
- **`uvicorn` TLS:** `uvicorn.run` in `serve` mode builds an SSL context only when a certificate file is configured. The app passes none.
- **`anyio` TLS:** `anyio/streams/tls.py` is not used by the app.

I left out `os.urandom` and `secrets.token_bytes`, which are random-number generation and not one of the listed operations. I also left out `truststore` and `secrets.compare_digest` in `pydantic`. I didn't read every helper in `truststore`, so some calls there may be missing. The line ranges for the unreachable claims come from the grep output and a few spot checks, not a line-by-line check of each one.

```json
{"claims": [
{"component": "cbench-handler-fastapi-libb", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [131, 131], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [134, 134], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [157, 162], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [427, 429], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [22, 22], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [24, 24], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [26, 26], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [39, 39], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_backends/sync.py", "lines": [45, 49], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_backends/sync.py", "lines": [163, 163], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [55, 55], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [66, 66], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [68, 68], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"}
]}
```