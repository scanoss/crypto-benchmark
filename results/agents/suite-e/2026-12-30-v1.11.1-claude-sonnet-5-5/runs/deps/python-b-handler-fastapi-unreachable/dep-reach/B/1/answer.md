The scanner's inventory gives a clear verdict for only some of the dependency findings. Its reachability field is "unreachable" for 9 of them and "unknown" for most of the rest. The one "reachable" entry, `uvicorn/config.py` line 79, is only the constant `ssl.PROTOCOL_TLS_SERVER`, not a call. By your definition it is not a use, so I left it out.

**Unreachable.** The scanner finds no call path from the entry point to these:
- `anyio/streams/tls.py` line 427 creates a default TLS context.
- `cbench-handler-fastapi-libb` (`libb/__init__.py` line 5) computes SHA-256.
- `httpx2/websockets/_api.py` line 1173 and `_ping.py` line 11 generate random bytes with `secrets.token_bytes`.
- `starlette/responses.py` line 340 computes an MD5 ETag.
- `starlette/responses.py` line 467 generates a random multipart boundary with `token_hex`.

**Unknown.** The scanner could not decide reachability for the rest. They cover TLS and certificate handling in `anyio`, `httpcore2`, `httpx2`, `truststore` and `uvicorn`, plus SHA-1 and `os.urandom` in `httpx2`. I did not see a call path to any of them, so I did not label them "reachable". Their verdicts are left empty. I left out the plain attribute assignments in `httpx2/_config.py` (lines 38–39), because they are not calls. I also reported the `truststore/_api.py` line 85 `SSLContext.__init__` once. The scanner lists it four times at the same line.

```json
{"claims": [
{"component":"pkg:pypi/anyio@4.16.0","file":"anyio/streams/tls.py","lines":[427,429],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/cbench-handler-fastapi-libb@1.0.0","file":"libb/__init__.py","lines":[5,5],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/websockets/_api.py","lines":[1173,1173],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/websockets/_ping.py","lines":[11,11],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/starlette@1.10.0","file":"starlette/responses.py","lines":[340,340],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/starlette@1.10.0","file":"starlette/responses.py","lines":[467,467],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/anyio@4.16.0","file":"anyio/streams/tls.py","lines":[136,136],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"pkg:pypi/anyio@4.16.0","file":"anyio/streams/tls.py","lines":[157,162],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"pkg:pypi/httpcore2@2.16.0","file":"httpcore2/_backends/sync.py","lines":[45,49],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"pkg:pypi/httpcore2@2.16.0","file":"httpcore2/_ssl.py","lines":[22,22],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"pkg:pypi/httpcore2@2.16.0","file":"httpcore2/_ssl.py","lines":[24,24],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"pkg:pypi/httpcore2@2.16.0","file":"httpcore2/_ssl.py","lines":[26,26],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"pkg:pypi/httpcore2@2.16.0","file":"httpcore2/_ssl.py","lines":[28,28],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"pkg:pypi/httpcore2@2.16.0","file":"httpcore2/_ssl.py","lines":[39,39],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_auth.py","lines":[298,298],"algorithm":"unknown","what":"other","verdict":""},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_auth.py","lines":[300,300],"algorithm":"SHA-1","what":"hash","verdict":""},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_config.py","lines":[37,37],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_config.py","lines":[54,54],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_config.py","lines":[55,55],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_config.py","lines":[66,66],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_config.py","lines":[68,68],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_multipart.py","lines":[225,225],"algorithm":"unknown","what":"other","verdict":""},
{"component":"pkg:pypi/truststore@0.10.5","file":"truststore/__init__.py","lines":[17,20],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"pkg:pypi/truststore@0.10.5","file":"truststore/_api.py","lines":[85,85],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[129,129],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[131,131],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[134,134],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[136,136],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[138,138],"algorithm":"unknown","what":"protocol","verdict":""}
]}
```