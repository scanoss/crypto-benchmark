I found 39 findings in the dependencies. The inventory proves a call path for only one real use. It marks a few more as unreachable, and for most findings it gives no reachability answer ("unknown"). I didn't turn "unknown" into a verdict, because no tool output shows a call path either way. I left the verdict empty for those.

**Reachable (call path from the entry point shown)**
- `libb/__init__.py:5` in `cbench-handler-fastapi-libb` computes SHA-256. The path is `liba.fingerprint` → `libb.digest` → `hashlib.sha256`.

**Unreachable (no call path)**
- `anyio/streams/tls.py:427-429` creates a default TLS context.
- `httpx2/websockets/_api.py:1173` generates the websocket key with `secrets.token_bytes`.
- `httpx2/websockets/_ping.py:11` generates random bytes with `secrets.token_bytes`.
- `starlette/responses.py:340` computes an MD5 ETag.
- `starlette/responses.py:467` generates a multipart boundary with `secrets.token_hex`.

**Reachability unknown (verdict left empty)**
- anyio: TLS context creation and `wrap_bio` in `streams/tls.py`.
- httpcore2: TLS contexts, a truststore context and CA loading in `_ssl.py`, and `wrap_bio` in `_backends/sync.py`.
- httpx2:
  - SHA-1 digest auth and `os.urandom` in `_auth.py`.
  - TLS contexts and cert-chain loading in `_config.py`.
  - A multipart boundary from `os.urandom` in `_multipart.py`.
- truststore: `wrap_bio` in `__init__.py`, plus the context constructor in `_api.py:85`. The inventory lists that constructor four times, and I report it once.
- uvicorn: the TLS context, cert chain, CA loading, cipher setting and ALPN in `config.py`.

I left out findings that are constants or configuration values, not calls:
- `uvicorn/config.py:79`, which is a protocol constant.
- `httpx2/_config.py:38-39`, which set `check_hostname = False` and `verify_mode = CERT_NONE`. These disable certificate verification, which is worth a look even though they aren't calls.

```json
{"claims": [
{"component":"pkg:pypi/cbench-handler-fastapi-libb@1.0.0","file":"libb/__init__.py","lines":[5,5],"algorithm":"SHA-256","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/anyio@4.16.0","file":"anyio/streams/tls.py","lines":[427,429],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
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