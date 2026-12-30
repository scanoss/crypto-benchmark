Of the cryptographic uses in the dependencies, none is reachable from the entry point. I read the code but did not run it, so this is a static judgement. The one use the scanner marked reachable is not a use (see the uvicorn item below).

**Entry point.** `app/main.py` registers only `/health`. `liba.fingerprint`, which calls `libb.digest` (SHA-256), is defined but never registered as a route. The program runs in one of two modes:
- **`serve` mode** starts `uvicorn.run(app)` with no SSL options. `Config.is_ssl` is false, so `create_ssl_context` in `uvicorn/config.py` never runs. The `ssl.PROTOCOL_TLS_SERVER` hit at line 79 is a constant assignment, not a call. The scanner's "reachable" label is wrong, so I left it out.
- **Default mode** answers one request through `TestClient(app).get("/fingerprint?data=hello")`. That path is `starlette.testclient`, then `httpx2.Client`, then a custom in-process transport. Because a transport is supplied, `httpx2/_transports/default.py` never calls `create_ssl_context`, so no TLS context is built. I did not check the proxy-from-environment path. The default `run.txt` output is a 404 for `/fingerprint`, which matches the route not being registered.

**Why the rest is unreachable:**
- **httpx2:** Digest auth (SHA-1 and `os.urandom`) is never used, and the request has no multipart body. The websocket helpers are not called.
- **httpcore2, truststore and anyio:** These TLS setup calls (`ssl.create_default_context`, `wrap_bio`, `truststore.SSLContext`) sit behind the real network transport or anyio's TLS streams, which this app doesn't use.
- **starlette:** The MD5 ETag is in `FileResponse`, and `token_hex` is in the multipart-style response. Neither is used.
- **libb:** The SHA-256 digest is reachable only through the unregistered `fingerprint` route.
- **uvicorn:** The SSL context setup runs only when TLS options are given.

I left out the four identical `truststore/_api.py` line 85 findings, which are a single `__init__` rather than separate calls. I also left out the plain attribute assignments `check_hostname` and `verify_mode`, because they are not calls.

```json
{"claims": [
{"component": "pkg:pypi/cbench-handler-fastapi-libb@1.0.0", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_auth.py", "lines": [298, 298], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_multipart.py", "lines": [225, 225], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/websockets/_api.py", "lines": [1173, 1173], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/websockets/_ping.py", "lines": [11, 11], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [55, 55], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [66, 66], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [68, 68], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [22, 22], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [24, 24], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [26, 26], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [39, 39], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_backends/sync.py", "lines": [45, 49], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/starlette@1.10.0", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/starlette@1.10.0", "file": "starlette/responses.py", "lines": [467, 467], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/anyio@4.16.0", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/anyio@4.16.0", "file": "anyio/streams/tls.py", "lines": [157, 162], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/anyio@4.16.0", "file": "anyio/streams/tls.py", "lines": [427, 429], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/truststore@0.10.5", "file": "truststore/__init__.py", "lines": [17, 20], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [131, 131], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [134, 134], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [138, 138], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```