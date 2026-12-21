The application reaches one cryptographic use in its dependencies: SHA-256 in `libb`. I read the code and did not run the application.

**Reachable**
- `main.py` serves `/fingerprint` through `liba.fingerprint`. That calls `libb.digest`, which calls `hashlib.sha256` at `libb/__init__.py` line 5. The one-shot run (`run.txt`) prints the SHA-256 of "hello", which matches.

**Unreachable**
- **MD5:** `starlette/responses.py` line 340 builds a file ETag in `FileResponse`, which the app never uses.
- **SHA-1:** `httpx2/_auth.py` line 300 computes a Digest-auth client nonce, which the app never uses.
- **TLS contexts in `httpx2` and `httpcore2`:** `TestClient` gives `httpx2` an in-process transport, so no TLS context is built. `httpx2/_config.py` is where the context code lives, and the app never creates a context through it.
- **uvicorn TLS:** `uvicorn/config.py` line 129 builds a server TLS context only when SSL options are set. The app calls `uvicorn.run` without any, so this is unreachable on the app's configuration. This is a judgement call: a purely static call graph would count it as reachable.
- **`anyio` and `truststore`:** TLS contexts and sessions in `anyio/streams/tls.py`, plus the `truststore/__init__.py` line 17 probe, are never called.

I left out `base64`, `secrets.compare_digest`, `os.urandom` and `secrets.token_bytes` calls, because they are encoding or random-byte uses rather than the operations you listed. I also left out the Windows and macOS `truststore` modules, because they only run on those platforms.

```json
{"claims": [
{"component": "libb", "file": "libb/__init__.py", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [340, 340], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_auth.py", "lines": [300, 300], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [37, 37], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpx2", "file": "httpx2/_config.py", "lines": [54, 55], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [22, 22], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [24, 24], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [26, 26], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_ssl.py", "lines": [28, 28], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_backends/sync.py", "lines": [45, 45], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "httpcore2", "file": "httpcore2/_backends/sync.py", "lines": [163, 163], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "uvicorn", "file": "uvicorn/config.py", "lines": [129, 129], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [136, 136], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [157, 157], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "anyio", "file": "anyio/streams/tls.py", "lines": [427, 427], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "truststore", "file": "truststore/__init__.py", "lines": [17, 17], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```