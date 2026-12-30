None of the dependency cryptography is reachable from the entry point, `app/main.py`. I read the entry point and the dependency code with Read and Grep. I didn't execute anything.

- **`libb/__init__.py` SHA-256:** `app/main.py` defines `fingerprint()`, which calls `liba` and then `libb.digest`. It never registers `/fingerprint` as a route. Only `/health` is registered, so the SHA-256 call is unreachable.
- **uvicorn TLS:** `uvicorn.run(app, host=..., port=...)` sets no `ssl_keyfile`, `ssl_certfile` or SSL context factory. So `Config.is_ssl` is false and `create_ssl_context` in `uvicorn/config.py` never runs.
- **uvicorn line 79:** This is the constant `ssl.PROTOCOL_TLS_SERVER`, not a call. The scanner marks it reachable, but it isn't a use, so I left it out.
- **httpx2, httpcore2, truststore and anyio TLS:** `TestClient` passes its own in-process transport to `httpx.Client`, so `_init_transport` returns early. No `HTTPTransport` is built, and no SSL context, certificate or truststore code runs. `anyio/streams/tls.py` is only used by TLS streams, which the app doesn't open.
- **Hashes and random bytes:** `httpx2/_auth.py` is digest auth only. `_multipart.py` is only used for file uploads. The websocket code is not used. The app's single GET request uses none of these. The same goes for the `starlette/responses.py` MD5 ETag and multipart boundary, because the app only returns a `PlainTextResponse`.

I couldn't use Bash, so I never confirmed the call paths by running the app. The verdicts come from reading the code. The scanner's "unknown" findings are all judged unreachable on that basis.

The scanner reported `truststore/_api.py:85` four times with the same lines. I report it once. It also reported `truststore/__init__.py:17` twice, once for `create_default_context` and once for `wrap_bio`. That is the same call, spanning lines 17–20, so I report it once.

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
{"component":"pkg:pypi/truststore@0.10.5","file":"truststore/_api.py","lines":[85,85],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[129,129],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[131,131],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[134,134],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[136,136],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[138,138],"algorithm":"unknown","what":"protocol","verdict":"unreachable"}
]}
```