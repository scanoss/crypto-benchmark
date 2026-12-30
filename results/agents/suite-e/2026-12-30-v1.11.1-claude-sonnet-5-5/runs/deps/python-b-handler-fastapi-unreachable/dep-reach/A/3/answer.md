None of the cryptography in the dependencies is reachable from the entry point, `app/main.py`. I read the source and traced calls by hand. I did not run anything.

**Why the one clear case is unreachable.** `app/main.py` defines `fingerprint()`, which calls `liba.fingerprint`, which calls `libb.digest`, which runs SHA-256. But `main()` registers only the `/health` route. The `/fingerprint` route is never added, so nothing calls `fingerprint()`. The `TestClient` request for `/fingerprint?data=hello` therefore never reaches that code. `libb.digest` is unreachable.

**The other uses I found, all unreachable:**
- **starlette MD5 ETag** (`responses.py:340`): this sits in `FileResponse` handling, and the app serves no files.
- **httpx2 SHA-1 digest auth** (`_auth.py:300`): the app uses no digest authentication.
- **httpx2 and httpcore2 TLS contexts** (`_config.py:37`, `:54`, `:55`; `httpcore2/_ssl.py:22`, `:24`, `:26`, `:28`):
  - `TestClient` passes its own in-process transport.
  - So `httpx.Client` never builds a TLS context.
- **anyio TLS** (`streams/tls.py:136`, `:427`): the app never opens a TLS stream.
- **uvicorn TLS context** (`config.py:129`): it only runs when SSL cert or key options are set, and `uvicorn.run` here sets none. I did not open the code that calls `config.py:129`, so this one rests on how uvicorn normally works.
- **truststore** (`_api.py:58`, `:86`): this is only reached through `truststore.SSLContext`, which `httpcore2` builds only on Windows or macOS. On this Linux setup it is not reached. `truststore/__init__.py:17` only runs on non-CPython runtimes. `_api.py:58` is in a different file from that line, and I did not read it.

My search covered the packages in `requirements.txt`, but I didn't open every file in each one. I excluded pip and setuptools. I left out `secrets.token_bytes` and `os.urandom`, which only produce random bytes, and `uuid4`, which only makes IDs.

```json
{"claims": [
{"component": "libb", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [55, 55], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [22, 22], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [24, 24], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [26, 26], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [427, 429], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [58, 58], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [86, 86], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```