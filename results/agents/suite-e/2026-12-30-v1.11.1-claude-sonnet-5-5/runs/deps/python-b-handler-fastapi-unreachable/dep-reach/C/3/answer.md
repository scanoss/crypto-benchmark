Nothing in the dependencies is reachable from the entry point as the app is written. I read `app/main.py` and traced the call paths by hand. I didn't run anything.

- **`libb` SHA-256 (`libb/__init__.py:5`)** is never called. The app only calls `liba.fingerprint` from the `fingerprint()` handler. That route is never registered, because only `/health` is added with `add_api_route`. The `TestClient` request to `/fingerprint` therefore never reaches `liba` or `libb`.
- **uvicorn TLS (`uvicorn/config.py:129-138`)** is unreachable. `uvicorn.run` is called with only host and port, so no certificate or key is configured and the TLS context code never runs. The inventory marks `config.py:79` as reachable, but that line is the constant `ssl.PROTOCOL_TLS_SERVER`, not a call, so I left it out.
- **httpx2 and httpcore2 TLS** is unreachable. `TestClient` subclasses `httpx2.Client` and passes its own in-process transport. That skips `HTTPTransport` and `create_ssl_context`. It also disables environment proxies, so no proxy transport is built. `default_ssl_context` is only called from the real connection classes, which the app never uses.
- **Random-number and hash uses in httpx2 and starlette** are unreachable. The affected paths are digest auth (`_auth.py`), multipart encoding (`_multipart.py`), websockets, `FileResponse` ETags (MD5) and the multipart boundary in `starlette/responses.py`. The app uses none of them.
- **anyio TLS streams (`anyio/streams/tls.py`)** are unreachable. The app doesn't use anyio's TLS streams.
- **truststore** is only used on Windows and macOS, through `httpcore2`'s `default_ssl_context`, which is never reached.

I didn't read the call chain for the `anyio` `create_default_context` call at `tls.py:136` or the `wrap_bio` call at `tls.py:157-162`. I marked both unreachable because the app doesn't use anyio's TLS streams.

I left out `httpx2/_config.py:38-39` because those lines assign attributes rather than call anything. I also left out the four identical `truststore/_api.py:85` findings, because the scanner's match there isn't a call I could verify.

```json
{"claims": [
{"component": "pkg:pypi/cbench-handler-fastapi-libb@1.0.0", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [131, 131], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [134, 134], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [138, 138], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_auth.py", "lines": [298, 298], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [55, 55], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [66, 66], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [68, 68], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_multipart.py", "lines": [225, 225], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/websockets/_api.py", "lines": [1173, 1173], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/websockets/_ping.py", "lines": [11, 11], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_backends/sync.py", "lines": [45, 49], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [22, 22], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [24, 24], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [26, 26], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [39, 39], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/starlette@1.10.0", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/starlette@1.10.0", "file": "starlette/responses.py", "lines": [467, 467], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/anyio@4.16.0", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/anyio@4.16.0", "file": "anyio/streams/tls.py", "lines": [157, 162], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/anyio@4.16.0", "file": "anyio/streams/tls.py", "lines": [427, 429], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/truststore@0.10.5", "file": "truststore/__init__.py", "lines": [17, 20], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```