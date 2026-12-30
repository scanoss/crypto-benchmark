This repository uses MD5 or SHA-1 in 30 places, and 25 of them are safe. I didn't open the source files. Everything below comes from the scanner's inventory, including its matched code snippets.

**Unsafe (5): HTTP Digest authentication in `worked/httpx/raw/auth.py`, lines 85 and 89–91.**
- Line 85 builds the client nonce (`cnonce`) from an MD5 of the current time. That nonce is predictable.
- Lines 89–91 compute the Digest `ha1`, `ha2` and response hash with MD5. These hashes are how the client proves it knows the password.
- The scanner marks these as unreachable from the project's entry points. They still rely on MD5 for authentication, so I mark them unsafe.

**Safe (25): nothing relies on the hash for security.**
- **MD5 for change detection:**
  - `graphify/detect.py:2469` hashes files for a manifest. It passes `usedforsecurity=False`.
  - `graphify/watch.py:1986–1988` is a digest of the scanned paths. It passes `usedforsecurity=False`.
  - `graphify/watch.py:2012` hashes a file's bytes for build state. It passes `usedforsecurity=False`.
  - `tests/test_language_override_lifecycle.py:86` is a test checksum.
- **SHA-1 for short IDs, salts and filenames (truncated hex digests):**
  - `graphify/callflow_html.py:376` and `:667`
  - `graphify/export.py:668`, which carries a "not security" comment
  - `graphify/extract.py:470`
  - `graphify/extractors/engine.py:27`, `:1557`, `:7411–7412`, `:7415–7416`, `:8532–8533`, `:8536–8537`, `:8569–8570` and `:9200–9202`
  - `graphify/extractors/go.py:573`
  - `graphify/extractors/resolution.py:1129` and `:1312`
  - `graphify/extractors/rust.py:456`
  - `graphify/ids.py:90–92`
  - `graphify/scip_ingest.py:338`
  - `graphify/transcribe.py:63`, which names a download file from its URL
  - `tests/test_file_id_collision_4854.py:181` and `tests/test_js_import_resolution.py:26`
- **SHA-1 for MinHash:** `graphify/_minhash.py:47` takes the first 4 bytes of a SHA-1 digest to build a similarity signature for entity deduplication.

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