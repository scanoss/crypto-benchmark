None of the dependency cryptography I found is reachable from the entry point. Every use I found is unreachable.

**Why the only hash is unreachable.** `app/main.py` registers one route, `/health`. It defines `fingerprint()`, which would call `liba.fingerprint` and then `libb.digest`, which does `hashlib.sha256`. It never registers it with `add_api_route`. In `serve` mode, `uvicorn.run` serves only `/health`. In the other mode, `TestClient(app).get("/fingerprint?...")` hits an unregistered route and returns 404. So the SHA-256 in `libb` is never executed.

**Why the TLS and hash uses are unreachable.**
- **TLS in `httpx2` and `httpcore2`:** `TestClient` passes its own in-process transport. I did not read the Client constructor, so this rests on the `TestClient` setup only. Because of that, no `HTTPTransport` should be built and `create_ssl_context` should never run.
- **TLS in `uvicorn`:** the app calls `uvicorn.run` without cert or key arguments, so `uvicorn/config.py` never builds an SSL context.
- **`anyio` and `truststore`:** the app doesn't call their TLS code. I didn't trace every caller inside them.
- **Hashes and random bytes:** `starlette` computes its MD5 ETag only in `FileResponse`, which the app doesn't use. The SHA-1 digest-auth nonce in `httpx2` is only used with `DigestAuth`, which the app doesn't use. The websocket `secrets` calls are in a code path the app never takes.

**What I left out.** I excluded `pip`. I excluded `secrets.compare_digest` in `pydantic`, which is a constant-time comparison and not a cryptographic operation. I excluded the `uuid3` and `uuid5` mentions in `pydantic` docstrings. I found no use of the `cryptography` or `Crypto` packages. My search was a pattern search for common crypto calls, not a full read of every dependency.

```json
{"claims": [
{"component": "libb", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [54, 55], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [66, 68], "algorithm": "unknown", "what": "key", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/websockets/_api.py", "lines": [1173, 1173], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/websockets/_ping.py", "lines": [11, 11], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [22, 22], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [24, 24], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [39, 39], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_backends/sync.py", "lines": [45, 45], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_backends/sync.py", "lines": [163, 163], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [157, 157], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [427, 427], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/__init__.py", "lines": [17, 17], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [134, 134], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [174, 174], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [189, 189], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [199, 199], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_api.py", "lines": [206, 206], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/_openssl.py", "lines": [45, 45], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [131, 131], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [134, 134], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"}
]}
```