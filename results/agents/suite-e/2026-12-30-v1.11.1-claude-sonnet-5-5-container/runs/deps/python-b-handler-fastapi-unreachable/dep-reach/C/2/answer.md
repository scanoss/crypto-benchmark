Nothing in the dependencies is reachable from the entry point. I read the application's code and the dependency code that matters, but I did not run the application.

**Why nothing is reached**
- **Two modes in `main.py`:** `main()` either runs `uvicorn.run(app, host="127.0.0.1", port=8080)` when called with `serve`, or answers one request through `TestClient` and exits.
- **Hash in `libb`:** the `fingerprint` handler is defined but never registered as a route. Only `/health` is registered, and it returns a plain "ok". So `liba.fingerprint` and the SHA-256 in `libb` are never called.
- **Uvicorn TLS:** `uvicorn.run` is given no `ssl_*` arguments. The TLS-context code in `uvicorn/config.py` (lines 129–138) only runs when a key or certificate is configured, so it never runs. The scanner flagged line 79 as reachable, but that line is only a constant (`ssl.PROTOCOL_TLS_SERVER`), not a call, so I left it out.
- **`TestClient` TLS:** `TestClient` passes an in-process `_TestClientTransport` to `httpx2.Client`. When a transport is supplied, `_init_transport` returns it. No `HTTPTransport` is built and no environment proxies are read. So `create_ssl_context`, `httpcore2`, `truststore` and anyio's `TLSStream` are never reached.
- **Other `httpx2` and `starlette` uses:** digest auth, multipart bodies, websockets, the ETag hash and the multipart boundary are not called by this app.

I marked every use below `unreachable`. For most of them the scanner said `unknown`. I added the checks above to settle those. I left out the four duplicate `truststore/_api.py:85` findings, because they point at a symbol name rather than a call. I kept one `truststore/__init__.py` finding, since its lines 17–20 cover both scanner entries for that call. I also left out the `check_hostname` and `verify_mode` assignments in `httpx2/_config.py` (lines 38–39). They are attribute settings, not calls.

```json
{"claims": [
{"component":"pkg:pypi/cbench-handler-fastapi-libb@1.0.0","file":"libb/__init__.py","lines":[5,5],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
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
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[129,129],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[131,131],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[134,134],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[136,136],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[138,138],"algorithm":"unknown","what":"protocol","verdict":"unreachable"}
]}
```