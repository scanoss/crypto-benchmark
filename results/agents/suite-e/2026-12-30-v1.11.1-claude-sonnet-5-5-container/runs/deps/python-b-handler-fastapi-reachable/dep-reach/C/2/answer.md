Only one cryptographic use in the dependencies is reachable from the entry point: the SHA-256 digest in `libb`. Every other use is unreachable.

The entry point is `app/main.py`. Both of its modes (`serve` and the default in-process request) reach `/fingerprint` → `liba.fingerprint` → `libb.digest` → `hashlib.sha256`. That is the single reachable use.

**Why the rest are unreachable:**
- **uvicorn TLS (`uvicorn/config.py` 129–138):** this code only runs when a certificate or key file is configured. `uvicorn.run(app, host="127.0.0.1", port=8080)` sets neither, so it never runs. Line 79 is only a constant, so I didn't count it as a use.
- **httpx2 and httpcore2 TLS and certificates:** the no-`serve` mode uses starlette's `TestClient`, which is an `httpx2.Client` with a custom in-process transport. No `HTTPTransport` is built, so `create_ssl_context` never runs. I didn't trace the proxy-environment path. That includes `httpcore2` (the `_ssl.py` helpers and `_backends/sync.py`) and `truststore`.
- **httpx2 digest-auth nonce (`_auth.py`):** the SHA-1 and `os.urandom` calls only run for digest authentication, and the app doesn't use it.
- **httpx2 multipart boundary (`_multipart.py`):** it only runs when a request uploads files, and the app's request doesn't.
- **httpx2 websockets (`_api.py`, `_ping.py`):** the scanner marked both unreachable, and the app never opens a websocket.
- **starlette (`responses.py`):** the MD5 etag is only computed for `FileResponse`, and the multipart boundary only for `MultipartEncoder`-style responses. The app returns `PlainTextResponse`, so neither runs.
- **anyio TLS (`streams/tls.py`):** it only runs if the app wraps a stream in TLS, which it doesn't.

I judged these paths by reading the code, not by running the application. For `httpx2` TLS, the one thing I didn't trace is whether proxy settings in the environment could build a transport. That could only matter if proxy environment variables were set.

I left out scanner entries that aren't calls: the `check_hostname` and `verify_mode` assignments, and the `ssl.PROTOCOL_TLS_SERVER` constant. The four duplicate `truststore/_api.py:85` entries are reported once.

```json
{"claims": [
{"component":"pkg:pypi/cbench-handler-fastapi-libb@1.0.0","file":"libb/__init__.py","lines":[5,5],"algorithm":"SHA-256","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/anyio@4.16.0","file":"anyio/streams/tls.py","lines":[136,136],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/anyio@4.16.0","file":"anyio/streams/tls.py","lines":[157,162],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/anyio@4.16.0","file":"anyio/streams/tls.py","lines":[427,429],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/httpcore2@2.16.0","file":"httpcore2/_backends/sync.py","lines":[45,49],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/httpcore2@2.16.0","file":"httpcore2/_ssl.py","lines":[22,22],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/httpcore2@2.16.0","file":"httpcore2/_ssl.py","lines":[24,24],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/httpcore2@2.16.0","file":"httpcore2/_ssl.py","lines":[26,26],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/httpcore2@2.16.0","file":"httpcore2/_ssl.py","lines":[28,28],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/httpcore2@2.16.0","file":"httpcore2/_ssl.py","lines":[39,39],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_auth.py","lines":[298,298],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_auth.py","lines":[300,300],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_config.py","lines":[37,37],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_config.py","lines":[54,54],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_config.py","lines":[55,55],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_config.py","lines":[66,66],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_config.py","lines":[68,68],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_multipart.py","lines":[225,225],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/websockets/_api.py","lines":[1173,1173],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/websockets/_ping.py","lines":[11,11],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/starlette@1.10.0","file":"starlette/responses.py","lines":[340,340],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/starlette@1.10.0","file":"starlette/responses.py","lines":[467,467],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/truststore@0.10.5","file":"truststore/__init__.py","lines":[17,20],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/truststore@0.10.5","file":"truststore/_api.py","lines":[85,85],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[129,129],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[131,131],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[134,134],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[136,136],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[138,138],"algorithm":"unknown","what":"protocol","verdict":"unreachable"}
]}
```