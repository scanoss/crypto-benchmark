I found 40 MD5 or SHA-1 calls in the project's Python files. Only the four in `worked/httpx/raw/auth.py` are unsafe. That file does HTTP Digest authentication, so the hash protects a login. I read every other call as safe: they build identifiers, salts or change-detection checksums, and nothing relies on them for security.

**Unsafe (4 calls)**
- `worked/httpx/raw/auth.py` lines 85, 89, 90 and 91 use MD5 for the Digest client nonce, the HA1 and HA2 values and the final response hash. The response hash is the credential proof.

**Safe (36 calls)**
- **Change detection:** `graphify/detect.py` (line 2469, `_md5_file`) and `graphify/watch.py` (lines 1986 and 2012) use MD5 as a checksum to tell whether files changed. Their comments say so, and they pass `usedforsecurity=False`.
- **Identifiers and salts:** SHA-1 builds short IDs and collision salts in these files:
  - `graphify/_minhash.py`
  - `graphify/callflow_html.py`
  - `graphify/export.py`
  - `graphify/extract.py`
  - `graphify/ids.py`
  - `graphify/scip_ingest.py`
  - `graphify/transcribe.py`
  - `graphify/extractors/engine.py`
  - `graphify/extractors/go.py`
  - `graphify/extractors/rust.py`
  - `graphify/extractors/resolution.py`
- **MinHash:** `graphify/_minhash.py` line 47 uses SHA-1 for a MinHash similarity estimate, which isn't a security use.
- **Tests:** these call MD5 or SHA-1 to compute an expected checksum or salt:
  - `tests/test_file_id_collision_4854.py`
  - `tests/test_js_import_resolution.py`
  - `tests/test_language_override_lifecycle.py`
  - `tests/test_long_path_hashing.py`

```json
{"claims": [
{"component": "", "file": "graphify/_minhash.py", "lines": [47, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/callflow_html.py", "lines": [376, 376], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/callflow_html.py", "lines": [667, 667], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/detect.py", "lines": [2469, 2469], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/export.py", "lines": [668, 668], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extract.py", "lines": [470, 470], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/engine.py", "lines": [27, 27], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/engine.py", "lines": [1557, 1557], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/engine.py", "lines": [7411, 7412], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/engine.py", "lines": [7415, 7416], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/engine.py", "lines": [8532, 8533], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/engine.py", "lines": [8535, 8536], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/engine.py", "lines": [8569, 8570], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/engine.py", "lines": [9200, 9202], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/go.py", "lines": [573, 573], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/resolution.py", "lines": [1129, 1129], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/resolution.py", "lines": [1312, 1312], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/extractors/rust.py", "lines": [456, 456], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/ids.py", "lines": [90, 92], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/scip_ingest.py", "lines": [338, 338], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/transcribe.py", "lines": [63, 63], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/watch.py", "lines": [1986, 1988], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "graphify/watch.py", "lines": [2012, 2012], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "tests/test_file_id_collision_4854.py", "lines": [181, 181], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "tests/test_js_import_resolution.py", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "tests/test_language_override_lifecycle.py", "lines": [86, 86], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "worked/httpx/raw/auth.py", "lines": [85, 85], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "worked/httpx/raw/auth.py", "lines": [89, 89], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "worked/httpx/raw/auth.py", "lines": [90, 90], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "worked/httpx/raw/auth.py", "lines": [91, 91], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"}
]}
```