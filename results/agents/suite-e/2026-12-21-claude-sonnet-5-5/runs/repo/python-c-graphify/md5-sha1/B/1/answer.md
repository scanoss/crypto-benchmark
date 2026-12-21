Every use below is a Python hash call in the project's own source. The scanner found 8 MD5 uses and 22 SHA-1 uses. I found only the one unsafe place, the HTTP Digest authentication code. Everything else is non-security hashing, such as IDs, salts, filenames, change detection and MinHash. I judged "safe" or "unsafe" from the call text and call chains the scanner returned. I did not open the surrounding code.

**Unsafe: HTTP Digest authentication (`worked/httpx/raw/auth.py`, lines 85–91)**
- Line 85 builds the `cnonce` with MD5.
- Lines 89–91 compute `ha1`, `ha2` and the digest `response`.
- The hashes are computed from the username, password and nonce, and the server uses the result to authenticate the client. So authentication relies on MD5 here.
- This file isn't in a vendored directory, so I counted it as project code.
- The scanner marks it unreachable.

**Safe: MD5**
- `graphify/detect.py:2469` is a file-content fingerprint for change detection, with `usedforsecurity=False`.
- `graphify/watch.py:1986-1988` is a digest of the sorted path list, with `usedforsecurity=False`.
- `graphify/watch.py:2012` is a digest of file bytes, with `usedforsecurity=False`.
- `tests/test_language_override_lifecycle.py:86` is a test helper hashing a file.

**Safe: SHA-1**
- `graphify/_minhash.py:47` is the MinHash hash used for entity deduplication.
- These hash short strings to make IDs, salts, anchors or filenames, with truncated hex output:
  - `graphify/callflow_html.py:376`
  - `graphify/callflow_html.py:667`
  - `graphify/export.py:668`
  - `graphify/extract.py:470`
  - `graphify/extractors/engine.py:27`
  - `graphify/extractors/engine.py:1557`
  - `graphify/extractors/engine.py:7411-7412`
  - `graphify/extractors/engine.py:7415-7416`
  - `graphify/extractors/engine.py:8532-8533`
  - `graphify/extractors/engine.py:8536-8537`
  - `graphify/extractors/engine.py:8569-8570`
  - `graphify/extractors/engine.py:9200-9202`
  - `graphify/extractors/go.py:573`
  - `graphify/extractors/resolution.py:1129`
  - `graphify/extractors/resolution.py:1312`
  - `graphify/extractors/rust.py:456`
  - `graphify/ids.py:90-92`
  - `graphify/scip_ingest.py:338`
  - `graphify/transcribe.py:63`
- Two tests compute the same salt to check ID collisions: `tests/test_file_id_collision_4854.py:181` and `tests/test_js_import_resolution.py:26`.

```json
{"claims": [
{"component": "", "file": "graphify/detect.py", "lines": [2469, 2469], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/watch.py", "lines": [1986, 1988], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/watch.py", "lines": [2012, 2012], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "tests/test_language_override_lifecycle.py", "lines": [86, 86], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "worked/httpx/raw/auth.py", "lines": [85, 85], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "worked/httpx/raw/auth.py", "lines": [89, 89], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "worked/httpx/raw/auth.py", "lines": [90, 90], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "worked/httpx/raw/auth.py", "lines": [91, 91], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "graphify/_minhash.py", "lines": [47, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/callflow_html.py", "lines": [376, 376], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/callflow_html.py", "lines": [667, 667], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/export.py", "lines": [668, 668], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extract.py", "lines": [470, 470], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/engine.py", "lines": [27, 27], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/engine.py", "lines": [1557, 1557], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/engine.py", "lines": [7411, 7412], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/engine.py", "lines": [7415, 7416], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/engine.py", "lines": [8532, 8533], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/engine.py", "lines": [8536, 8537], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/engine.py", "lines": [8569, 8570], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/engine.py", "lines": [9200, 9202], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/go.py", "lines": [573, 573], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/resolution.py", "lines": [1129, 1129], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/resolution.py", "lines": [1312, 1312], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/rust.py", "lines": [456, 456], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/ids.py", "lines": [90, 92], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/scip_ingest.py", "lines": [338, 338], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/transcribe.py", "lines": [63, 63], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "tests/test_file_id_collision_4854.py", "lines": [181, 181], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "tests/test_js_import_resolution.py", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"}
]}
```