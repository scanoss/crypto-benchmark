This repository uses MD5 in 8 places and SHA-1 in 22. Only 4 of those 30 are unsafe. All four are in `worked/httpx/raw/auth.py`, which implements HTTP Digest authentication. The other 26 are safe. I used the scanner inventory for this and did not open the source files myself.

**Unsafe (4 MD5 uses)**

`worked/httpx/raw/auth.py` computes the Digest-auth values `ha1` and `ha2` from the username, realm, password, method and path. It also computes the final response hash and the client nonce (`cnonce`). Here MD5 protects a password exchange, so something relies on it for security. The scanner marks these as unreachable from the project's entry points, so they are sample code rather than live code.

**Safe (26 uses)**

- **MD5, change detection** in `graphify/detect.py` (file fingerprint) and `graphify/watch.py` (scan digest and build state). These pass `usedforsecurity=False`.
- **MD5, test fingerprint** in `tests/test_language_override_lifecycle.py`.
- **SHA-1, ID and salt generation** for graph node IDs, filenames and anchors. This covers `graphify/callflow_html.py`, `graphify/export.py`, `graphify/extract.py`, `graphify/extractors/engine.py`, `go.py`, `resolution.py`, `rust.py`, `graphify/ids.py` and `graphify/scip_ingest.py`. It also covers the SHA-1 uses in `tests/test_file_id_collision_4854.py` and `tests/test_js_import_resolution.py`.
- **SHA-1, MinHash** in `graphify/_minhash.py`, used for similarity-based entity deduplication.
- **SHA-1, cache name** in `graphify/transcribe.py`, a short hash of a URL.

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