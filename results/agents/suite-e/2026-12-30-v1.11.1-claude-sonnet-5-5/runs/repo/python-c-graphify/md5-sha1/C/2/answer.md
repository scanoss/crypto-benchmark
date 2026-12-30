The repo uses MD5 in 8 places and SHA-1 in 22. Only the four MD5 calls in the HTTP Digest auth code are unsafe. The other 26 are safe. I judged this from the scanner's match text, call chains and surrounding names. I did not open the source files.

**Unsafe (4 MD5 calls)**
- `worked/httpx/raw/auth.py`, lines 85 and 89–91, is the HTTP Digest authentication code. Line 89 computes `ha1` from the username, realm and password. Lines 90 and 91 compute `ha2` and the final response hash that gets sent to the server. Line 85 builds the client nonce (`cnonce`) from the current time. These hashes are used to authenticate, so something relies on MD5 for security. The protocol requires MD5 here, and the hash is weak.

**Safe (26 calls)**
- **MD5 for change detection** in `graphify/detect.py` line 2469 and `graphify/watch.py` lines 1986–1988 and 2012. All three pass `usedforsecurity=False`. They fingerprint files and path lists to detect changes.
- **MD5 in a test**, `tests/test_language_override_lifecycle.py` line 86. It computes a file digest, and nothing relies on it for security.
- **SHA-1 as a short ID or salt.** Each of these takes the first 6 to 16 hex characters of a SHA-1 to name or de-duplicate nodes, anchors, filenames or cache keys:
  - `graphify/callflow_html.py`, lines 376 and 667
  - `graphify/export.py`, line 668 (marked `# nosec - not security`)
  - `graphify/extract.py`, line 470
  - `graphify/extractors/engine.py`, lines 27, 1557, 7411–7412, 7415–7416, 8532–8533, 8536–8537, 8569–8570 and 9200–9202
  - `graphify/extractors/go.py`, line 573
  - `graphify/extractors/resolution.py`, lines 1129 and 1312
  - `graphify/extractors/rust.py`, line 456
  - `graphify/ids.py`, lines 90–92
  - `graphify/scip_ingest.py`, line 338
  - `graphify/transcribe.py`, line 63
- **SHA-1 as a MinHash hash**, `graphify/_minhash.py` line 47. It feeds similarity estimation for entity de-duplication.
- **SHA-1 in tests**, `tests/test_file_id_collision_4854.py` line 181 and `tests/test_js_import_resolution.py` line 26. They recompute the same ID salts the code uses.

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