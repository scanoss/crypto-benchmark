Only one cryptographic use in the dependencies is reachable from the entry point `app/main.py`. It is the SHA-256 in `libb`. I judged reachability by reading `app/main.py`, `starlette/testclient.py` and the scanner's call chains. I did not trace every call path. Only the `libb` finding came from the scanner's own call chain; the rest of the reachability calls are my reading of the code.

**Reachable**
- `libb/__init__.py:5` calls `hashlib.sha256(data).digest()`. The path is `main.fingerprint` → `liba.fingerprint` → `libb.digest`. This is the only crypto the application runs. The `/fingerprint` route and the in-process `TestClient` request both reach it.

**Unreachable**
- **uvicorn TLS setup** (`uvicorn/config.py` lines 129, 131, 134, 136, 138). `uvicorn.run(app, host, port)` passes no `ssl_certfile` or `ssl_keyfile`, so uvicorn never builds an SSL context. The scanner marked line 79 as reachable, but that line is only a constant, so I left it out.
- **httpx2 TLS setup** (`httpx2/_config.py`, lines 37, 54, 55, 66 and 68). Starlette's `TestClient` hands httpx2 its own `_TestClientTransport`. httpx2 therefore never builds a TLS context or loads certificates. I did not check proxy environment variables, which could in principle create a real transport.
- **httpx2 Digest auth** (`httpx2/_auth.py` lines 298 and 300). The application never uses Digest auth.
- **httpx2 multipart boundary** (`httpx2/_multipart.py:225`). The application sends no multipart request.
- **httpx2 websockets** (`_api.py:1173`, `_ping.py:11`). The scanner marks both unreachable.
- **httpcore2 and truststore.** httpcore2 is only used through a real HTTP transport, which `TestClient` replaces. The TLS context calls in `httpcore2/_ssl.py` and `httpcore2/_backends/sync.py`, and all of `truststore`, are unreachable on that basis. truststore is used only through httpcore2's `_ssl.py`.
- **anyio TLS** (`anyio/streams/tls.py`). The application doesn't use anyio's TLS streams.
- **starlette** (`responses.py:340` MD5 ETag and `:467` `token_hex`). The application doesn't use `FileResponse` or multipart responses.

The `truststore` lines below are the scanner's `truststore/_api.py:85` findings (ids 29–32). I did not open that file.

```json
{"claims": [
{"component":"pkg:pypi/cbench-handler-fastapi-libb@1.0.0","file":"libb/__init__.py","lines":[5,5],"algorithm":"SHA-256","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[129,129],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[131,131],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[131,131],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[134,134],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[136,136],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[138,138],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_config.py","lines":[37,37],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_config.py","lines":[54,54],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_config.py","lines":[55,55],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_config.py","lines":[66,66],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_config.py","lines":[68,68],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_auth.py","lines":[298,298],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_auth.py","lines":[300,300],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_multipart.py","lines":[225,225],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/websockets/_api.py","lines":[1173,1173],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/websockets/_ping.py","lines":[11,11],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/httpcore2@2.16.0","file":"httpcore2/_ssl.py","lines":[22,22],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/httpcore2@2.16.0","file":"httpcore2/_ssl.py","lines":[24,24],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/httpcore2@2.16.0","file":"httpcore2/_ssl.py","lines":[26,26],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/httpcore2@2.16.0","file":"httpcore2/_ssl.py","lines":[28,28],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/httpcore2@2.16.0","file":"httpcore2/_ssl.py","lines":[39,39],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/httpcore2@2.16.0","file":"httpcore2/_backends/sync.py","lines":[45,49],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/anyio@4.16.0","file":"anyio/streams/tls.py","lines":[136,136],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/anyio@4.16.0","file":"anyio/streams/tls.py","lines":[157,162],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/anyio@4.16.0","file":"anyio/streams/tls.py","lines":[427,429],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/starlette@1.10.0","file":"starlette/responses.py","lines":[340,340],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/starlette@1.10.0","file":"starlette/responses.py","lines":[467,467],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/truststore@0.10.5","file":"truststore/__init__.py","lines":[17,20],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/truststore@0.10.5","file":"truststore/_api.py","lines":[85,85],"algorithm":"unknown","what":"protocol","verdict":"unreachable"}
]}
```