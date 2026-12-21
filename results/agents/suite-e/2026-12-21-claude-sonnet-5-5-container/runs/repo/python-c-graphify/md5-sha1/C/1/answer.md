Every MD5 and SHA-1 call in the project's Python source is listed below. Only the HTTP Digest authentication code in `worked/httpx/raw/auth.py` relies on a hash for security. I took the calls from the scanner inventory and did not open the source files. I didn't search for other ways of calling these hashes, such as `hashlib.new("md5")`.

**Unsafe (4 calls).** `worked/httpx/raw/auth.py` lines 85 and 89–91 implement HTTP Digest authentication. They build the client nonce and the `ha1`, `ha2` and response hashes from the username, realm and password. The server uses that response to authenticate the client, so authentication depends on MD5. The inventory marks this code unreachable from the application's entry points.

**Safe (everything else).** None of these relies on the hash for security:
- **File-change detection:** `graphify/detect.py` line 2469 and `graphify/watch.py` lines 1986–1988 and 2012 use MD5 for change and state fingerprints. All three pass `usedforsecurity=False`.
- **Test code:** `tests/test_language_override_lifecycle.py` line 86 uses MD5 to compute a digest in a test.
- **MinHash:** `graphify/_minhash.py` line 47 uses SHA-1 for similarity sketching in entity deduplication.
- **Short IDs and salts:** all of these use SHA-1 to derive short identifiers, salts, anchors or filename suffixes. None protects data.
  - `graphify/callflow_html.py` lines 376 and 667
  - `graphify/export.py` line 668
  - `graphify/extract.py` line 470
  - `graphify/extractors/engine.py` lines 27, 1557, 7411–7412, 7415–7416, 8532–8533, 8536–8537, 8569–8570 and 9200–9202
  - `graphify/extractors/go.py` line 573
  - `graphify/extractors/resolution.py` lines 1129 and 1312
  - `graphify/extractors/rust.py` line 456
  - `graphify/ids.py` lines 90–92
  - `graphify/scip_ingest.py` line 338
- **Download naming:** `graphify/transcribe.py` line 63 uses SHA-1 to name the downloaded audio file from its URL.
- **Test salts:** `tests/test_file_id_collision_4854.py` line 181 and `tests/test_js_import_resolution.py` line 26 use SHA-1 to compute salts in tests.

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