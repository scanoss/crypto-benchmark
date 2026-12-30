I found 30 uses of MD5 or SHA-1 in the project's own Python code. Only the HTTP Digest authentication code relies on a hash for security. I judged each use from the call and the matched source line. I did not open the surrounding code, so these verdicts rest on what each call computes and how its result is used.

**Unsafe (4 uses)**
- `worked/httpx/raw/auth.py` lines 89–91 build the HTTP Digest authentication response with MD5. They hash the username, realm and password, then the method and path, then the final response. The server checks this response to authenticate the user, so something depends on MD5 for security.
- `worked/httpx/raw/auth.py` line 85 makes the Digest `cnonce` from MD5 of the current time. The `cnonce` is meant to be an unpredictable nonce, and a timestamp hash is guessable. It is a weak security-relevant use.

**Safe (26 uses)**
- **Change detection and fingerprints**
  - `graphify/detect.py` line 2469 hashes file contents for manifest change detection. It passes `usedforsecurity=False`.
  - `graphify/watch.py` lines 1986–1988 and 2012 compute a scan digest and build-state hash. Both pass `usedforsecurity=False`.
  - `tests/test_language_override_lifecycle.py` line 86 hashes a file in a test.
- **Hashing for similarity**
  - `graphify/_minhash.py` line 47 uses SHA-1 as the hash inside a MinHash used for entity deduplication.
- **Short identifiers, salts and filename suffixes** (all truncated digests used only for naming)
  - `graphify/callflow_html.py` lines 376 and 667
  - `graphify/export.py` line 668
  - `graphify/extract.py` line 470
  - `graphify/extractors/engine.py` lines 27, 1557, 7411–7412, 7415–7416, 8532–8533, 8536–8537, 8569–8570 and 9200–9202
  - `graphify/extractors/go.py` line 573
  - `graphify/extractors/resolution.py` lines 1129 and 1312
  - `graphify/extractors/rust.py` line 456
  - `graphify/ids.py` lines 90–92
  - `graphify/scip_ingest.py` line 338
  - `graphify/transcribe.py` line 63, which keys a downloaded audio file by a hash of its URL
  - `tests/test_file_id_collision_4854.py` line 181
  - `tests/test_js_import_resolution.py` line 26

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