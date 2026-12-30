I found 30 uses of MD5 or SHA-1 in the project's Python files. 25 are safe, and 5 are unsafe, all in `worked/httpx/raw/auth.py`. I judged each from the scanner's match text and call chains. I did not open the source files.

**Unsafe (5): HTTP Digest authentication in `worked/httpx/raw/auth.py`**
- Line 85 builds the client nonce (`cnonce`) from MD5 of the current time. That makes it a predictable nonce.
- Lines 89–91 compute `ha1`, `ha2` and the response hash with MD5. The password goes into `ha1`, and the server checks the response hash to authenticate the client.
- The scanner marks all of these as unreachable from an entry point. The hash is still the security mechanism in this code.

**Safe (25): nothing relies on the hash for security**
- **Change detection, MD5:**
  - `graphify/detect.py:2469` hashes files for the manifest.
  - `graphify/watch.py:1986-1988` and `graphify/watch.py:2012` build scan and build-state digests.
  - The first two pass `usedforsecurity=False`.
- **MinHash for entity deduplication, SHA-1:** `graphify/_minhash.py:47` takes the first 4 bytes of the digest as a similarity hash.
- **Stable IDs, salts, anchors and filenames, SHA-1:**
  - `graphify/callflow_html.py:376` and `667`
  - `graphify/export.py:668`
  - `graphify/extract.py:470`
  - `graphify/extractors/engine.py:27`, `1557`, `7411-7412`, `7415-7416`, `8532-8533`, `8536-8537`, `8569-8570` and `9200-9202`
  - `graphify/extractors/go.py:573`
  - `graphify/extractors/resolution.py:1129` and `1312`
  - `graphify/extractors/rust.py:456`
  - `graphify/ids.py:90-92`
  - `graphify/scip_ingest.py:338`
  - `graphify/transcribe.py:63`
- **Tests:**
  - `tests/test_language_override_lifecycle.py:86` (MD5 of a file) computes a file digest for the test.
  - `tests/test_file_id_collision_4854.py:181` and `tests/test_js_import_resolution.py:26` (SHA-1) recompute the salts the code uses.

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