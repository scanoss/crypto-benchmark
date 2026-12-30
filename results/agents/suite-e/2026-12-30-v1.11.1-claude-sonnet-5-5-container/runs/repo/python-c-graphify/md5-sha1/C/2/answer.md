I found 30 MD5 or SHA-1 calls in the project's Python files. I judged each one from the inventory's match text and call chain, and I didn't open the source files. Four of the calls are unsafe and 26 are safe.

**Unsafe (4 calls):** `worked/httpx/raw/auth.py` lines 85 and 89–91 are in `DigestAuth._build_credentials`. They build an HTTP Digest authentication response.
- Line 89 hashes the username, realm and password (`ha1`).
- Lines 90 and 91 hash the request line (`ha2`) and then the final response value. Authentication depends on both.
- Line 85 derives the client nonce (`cnonce`) from `time.time()`, so it is predictable.
- Digest auth requires MD5 (RFC 2617), and these calls don't pass `usedforsecurity=False`.

**Safe (26 calls):** In each of these, nothing relies on the hash for security.
- **MD5, change detection:**
  - `graphify/detect.py` line 2469 hashes file contents and already passes `usedforsecurity=False`.
  - `graphify/watch.py` lines 1986–1988 and 2012 compare the scan and build state and also pass the flag.
- **MD5, test:** `tests/test_language_override_lifecycle.py` line 86 hashes a file's bytes in a test.
- **SHA-1, MinHash:** `graphify/_minhash.py` line 47 uses the first 4 bytes of the digest for near-duplicate detection.
- **SHA-1, short IDs, salts and filename suffixes:** Every call here truncates the digest to build a node ID, salt, anchor or filename suffix. This covers the other 21 calls in the project's own code:
  - `graphify/callflow_html.py` lines 376 and 667
  - `graphify/export.py` line 668
  - `graphify/extract.py` line 470
  - `graphify/extractors/engine.py` lines 27, 1557, 7411–7412, 7415–7416, 8532–8533, 8536–8537, 8569–8570 and 9200–9202
  - `graphify/extractors/go.py` line 573
  - `graphify/extractors/resolution.py` lines 1129 and 1312
  - `graphify/extractors/rust.py` line 456
  - `graphify/ids.py` lines 90–92
  - `graphify/scip_ingest.py` line 338
  - `graphify/transcribe.py` line 63 (a URL hash used as a name)
- **SHA-1, test code:** `tests/test_file_id_collision_4854.py` line 181 and `tests/test_js_import_resolution.py` line 26 compute expected salts, mirroring the ID logic above.

```json
{"claims": [
{"component":"","file":"graphify/detect.py","lines":[2469,2469],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/watch.py","lines":[1986,1988],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/watch.py","lines":[2012,2012],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"tests/test_language_override_lifecycle.py","lines":[86,86],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"worked/httpx/raw/auth.py","lines":[85,85],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"worked/httpx/raw/auth.py","lines":[89,89],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"worked/httpx/raw/auth.py","lines":[90,90],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"worked/httpx/raw/auth.py","lines":[91,91],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"graphify/_minhash.py","lines":[47,47],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/callflow_html.py","lines":[376,376],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/callflow_html.py","lines":[667,667],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/export.py","lines":[668,668],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/extract.py","lines":[470,470],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/extractors/engine.py","lines":[27,27],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/extractors/engine.py","lines":[1557,1557],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/extractors/engine.py","lines":[7411,7412],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/extractors/engine.py","lines":[7415,7416],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/extractors/engine.py","lines":[8532,8533],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/extractors/engine.py","lines":[8536,8537],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/extractors/engine.py","lines":[8569,8570],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/extractors/engine.py","lines":[9200,9202],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/extractors/go.py","lines":[573,573],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/extractors/resolution.py","lines":[1129,1129],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/extractors/resolution.py","lines":[1312,1312],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/extractors/rust.py","lines":[456,456],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/ids.py","lines":[90,92],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/scip_ingest.py","lines":[338,338],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/transcribe.py","lines":[63,63],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"tests/test_file_id_collision_4854.py","lines":[181,181],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"tests/test_js_import_resolution.py","lines":[26,26],"algorithm":"SHA-1","what":"hash","verdict":"safe"}
]}
```