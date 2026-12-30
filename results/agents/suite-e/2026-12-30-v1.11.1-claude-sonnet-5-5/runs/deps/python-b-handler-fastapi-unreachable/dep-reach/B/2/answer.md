The scanner gives a reachability verdict for only 7 of the 39 findings, so I can only give a verdict for those. For the other 32 it reports "unknown", and `inventory_get` showed no further call chain. I left those verdicts empty instead of guessing.

**Reachable:** nothing I can report as a cryptographic use. The one finding marked reachable is `uvicorn/config.py:79`. It only assigns the constant `ssl.PROTOCOL_TLS_SERVER`, and a constant is not a use.

**Unreachable (the scanner finds no call path from the entry point):**
- `anyio` 4.16.0, `streams/tls.py:427-429`: `ssl.create_default_context`.
- `cbench-handler-fastapi-libb` 1.0.0, `libb/__init__.py:5`: SHA-256.
- `httpx2` 2.16.0, `websockets/_api.py:1173` and `websockets/_ping.py:11`: `secrets.token_bytes` random-number generation.
- `starlette` 1.10.0, `responses.py:340`: MD5 used for an ETag. `responses.py:467`: `token_hex` random-number generation.

**Unknown (the scanner could not decide):**
- **`anyio`:** TLS context creation and `wrap_bio` in `streams/tls.py`.
- **`httpcore2`:** TLS contexts, certificate loading and `wrap_bio` in `_ssl.py` and `_backends/sync.py`.
- **`httpx2`:**
  - SHA-1 and `os.urandom` in `_auth.py`.
  - TLS context and certificate loading in `_config.py`.
  - `os.urandom` in `_multipart.py`.
- **`truststore`:** `wrap_bio` in `__init__.py`.
- **`uvicorn`:** TLS context, certificate chain, CA and cipher setup in `config.py`.

I left out three kinds of finding because they are not calls that perform a cryptographic operation:
- `httpx2/_config.py:38-39` are attribute assignments.
- The four `truststore/_api.py:85` entries repeat one constructor reference.
- The `uvicorn/config.py:79` constant described above.

```json
{"claims": [
{"component": "pkg:pypi/anyio@4.16.0", "file": "anyio/streams/tls.py", "lines": [427, 429], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/cbench-handler-fastapi-libb@1.0.0", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/websockets/_api.py", "lines": [1173, 1173], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/websockets/_ping.py", "lines": [11, 11], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/starlette@1.10.0", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/starlette@1.10.0", "file": "starlette/responses.py", "lines": [467, 467], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/anyio@4.16.0", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "pkg:pypi/anyio@4.16.0", "file": "anyio/streams/tls.py", "lines": [157, 162], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_backends/sync.py", "lines": [45, 49], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [22, 22], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [24, 24], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [26, 26], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "pkg:pypi/httpcore2@2.16.0", "file": "httpcore2/_ssl.py", "lines": [39, 39], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_auth.py", "lines": [298, 298], "algorithm": "unknown", "what": "other", "verdict": ""},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": ""},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [55, 55], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [66, 66], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_config.py", "lines": [68, 68], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "pkg:pypi/httpx2@2.16.0", "file": "httpx2/_multipart.py", "lines": [225, 225], "algorithm": "unknown", "what": "other", "verdict": ""},
{"component": "pkg:pypi/truststore@0.10.5", "file": "truststore/__init__.py", "lines": [17, 20], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [131, 131], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [134, 134], "algorithm": "unknown", "what": "certificate", "verdict": ""},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "pkg:pypi/uvicorn@0.54.0", "file": "uvicorn/config.py", "lines": [138, 138], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```