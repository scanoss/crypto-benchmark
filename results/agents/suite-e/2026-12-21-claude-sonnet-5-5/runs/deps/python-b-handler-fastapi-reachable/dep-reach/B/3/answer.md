Only one of the 78 findings is reachable from the application's entry point. That is the SHA-256 call in `libb/__init__.py`, line 5. It is reached through `liba.fingerprint` and `libb.digest`.

I made these judgement calls:
- **Unknown reachability:** the scanner marked the SHA-224 call in pip's `build_tracker.py` as unknown. I reported it as unreachable, because no call path to it was shown.
- **Left out as non-uses:** constants and attribute assignments are not calls. That covers the `ssl.PROTOCOL_*` references, `ctx.check_hostname = False` and `ctx.verify_mode = ...`. It also covers four duplicate `truststore/_api.py:85` entries, which carry only a placeholder API name.
- **Not scored:** `os.urandom` and `secrets` calls are random-number generation. They are in the claims as `other` with algorithm "unknown".

Everything else is unreachable. By component:
- **pip:** 47 findings, none reachable.
- **httpx2, httpcore2, anyio, uvicorn, starlette and truststore:** all unreachable.
- **Call types:** these components make TLS context, certificate, hash and random-number calls.

```json
{"claims": [
{"component":"pkg:pypi/cbench-handler-fastapi-libb@1.0.0","file":"libb/__init__.py","lines":[5,5],"algorithm":"SHA-256","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/anyio@4.16.0","file":"anyio/streams/tls.py","lines":[136,136],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/anyio@4.16.0","file":"anyio/streams/tls.py","lines":[427,429],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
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
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/_multipart.py","lines":[225,225],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/websockets/_api.py","lines":[1173,1173],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/httpx2@2.16.0","file":"httpx2/websockets/_ping.py","lines":[11,11],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_internal/cache.py","lines":[29,29],"algorithm":"SHA-224","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_internal/cli/req_command.py","lines":[65,65],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_internal/commands/hash.py","lines":[56,56],"algorithm":"unknown","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_internal/operations/build/build_tracker.py","lines":[85,85],"algorithm":"SHA-224","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_internal/self_outdated_check.py","lines":[38,38],"algorithm":"SHA-224","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_internal/utils/hashes.py","lines":[80,80],"algorithm":"unknown","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_internal/utils/misc.py","lines":[662,662],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/cachecontrol/caches/file_cache.py","lines":[95,95],"algorithm":"SHA-224","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/distlib/database.py","lines":[1032,1032],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/distlib/index.py","lines":[269,269],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/distlib/index.py","lines":[270,270],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/distlib/util.py","lines":[1496,1496],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/distlib/util.py","lines":[1500,1500],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/distlib/util.py","lines":[1504,1504],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/distlib/util.py","lines":[1508,1508],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/requests/auth.py","lines":[148,148],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/requests/auth.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/requests/auth.py","lines":[164,164],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/requests/auth.py","lines":[172,172],"algorithm":"SHA-512","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/requests/auth.py","lines":[203,203],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/requests/auth.py","lines":[205,205],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/urllib3/contrib/_securetransport/low_level.py","lines":[229,229],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/urllib3/contrib/pyopenssl.py","lines":[172,172],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/urllib3/contrib/pyopenssl.py","lines":[231,231],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/urllib3/contrib/pyopenssl.py","lines":[232,232],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/urllib3/contrib/pyopenssl.py","lines":[391,391],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/urllib3/contrib/pyopenssl.py","lines":[432,432],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/urllib3/filepost.py","lines":[19,19],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/pip@24.0","file":"pip/_vendor/urllib3/util/ssl_.py","lines":[179,179],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/starlette@1.10.0","file":"starlette/responses.py","lines":[340,340],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/starlette@1.10.0","file":"starlette/responses.py","lines":[467,467],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/truststore@0.10.5","file":"truststore/__init__.py","lines":[17,17],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[129,129],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[131,131],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[134,134],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[136,136],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:pypi/uvicorn@0.54.0","file":"uvicorn/config.py","lines":[138,138],"algorithm":"unknown","what":"protocol","verdict":"unreachable"}
]}
```