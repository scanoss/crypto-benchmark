The repo uses MD5 or SHA-1 in 30 places. 26 are safe, non-cryptographic uses. The other 4 are unsafe: they are the HTTP Digest authentication code in `worked/httpx/raw/auth.py`. I judged each use from the scanner's match text and call chain. I did not open the source files.

**Unsafe (4 uses):**
- `worked/httpx/raw/auth.py` lines 85 and 89–91 are in `DigestAuth._build_credentials`. They build the client nonce, `ha1`, `ha2` and the response hash. The password and request details go into the digest and a server checks it, so the authentication depends on MD5.
- Line 85 is the client nonce, `md5(str(time.time()))`. It is weak because the time is predictable.
- The scanner lists these as reachable but with no callers.

**Safe (26 uses):** nothing relies on these hashes for security. They produce IDs, labels, filenames, cache or change-detection keys, or sketch values.
- **MD5, change detection:**
  - `graphify/detect.py` line 2469.
  - `graphify/watch.py` lines 1986–1988 and 2012.
  - All three pass `usedforsecurity=False`.
- **MD5, test:** `tests/test_language_override_lifecycle.py` line 86 computes a file digest.
- **SHA-1, MinHash:** `graphify/_minhash.py` line 47 takes the first 4 bytes of a SHA-1 digest as a MinHash value for entity deduplication.
- **SHA-1, short IDs, salts and anchors:**
  - `graphify/callflow_html.py` lines 376 and 667.
  - `graphify/export.py` line 668, a filename suffix marked `# nosec - not security`.
  - `graphify/extract.py` line 470.
  - `graphify/extractors/engine.py` lines 27, 1557, 7411–7412, 7415–7416, 8532–8533, 8536–8537, 8569–8570 and 9200–9202.
  - `graphify/extractors/go.py` line 573.
  - `graphify/extractors/resolution.py` lines 1129 and 1312.
  - `graphify/extractors/rust.py` line 456.
  - `graphify/ids.py` lines 90–92.
  - `graphify/scip_ingest.py` line 338.
  - `graphify/transcribe.py` line 63, which hashes a URL for a name.
- **SHA-1, tests:** `tests/test_file_id_collision_4854.py` line 181 and `tests/test_js_import_resolution.py` line 26 recompute the salts the code uses.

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