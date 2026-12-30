MD5 and SHA-1 appear in 30 places, all from the inventory scan. I did not open the source files, so the verdicts rest on each call's inventory match text and call chain. Only four calls, all in the HTTP Digest authentication code, are unsafe. The other 26 are safe.

**Unsafe: `worked/httpx/raw/auth.py` lines 85–91.** The file implements HTTP Digest authentication. It uses MD5 for the credential hash (`ha1`), the request hash (`ha2`), the response hash that proves knowledge of the password, and the client nonce (`cnonce`). The server relies on that response hash to authenticate the user, so a collision or preimage weakness in MD5 matters here. The scan marks this file unreachable from the application's entry points. It is still a security use of the hash.

**Safe: nothing relies on the hash for security.**
- **MD5 for change detection:** `graphify/detect.py` line 2469 and `graphify/watch.py` lines 1986–1988 and 2012 fingerprint files and path lists to detect changes. All three pass `usedforsecurity=False`.
- **MD5 in a test:** `tests/test_language_override_lifecycle.py` line 86 computes a file digest.
- **SHA-1 for node and anchor IDs:** these calls build short IDs, salts or filenames from names. They are in `graphify/callflow_html.py`, `graphify/export.py`, `graphify/extract.py`, `graphify/extractors/engine.py`, `graphify/extractors/go.py`, `graphify/extractors/resolution.py`, `graphify/extractors/rust.py` and `graphify/ids.py`. Several carry `usedforsecurity=False` or a `# nosec` comment.
- **SHA-1 for a cache key:** `graphify/scip_ingest.py` line 338 and `graphify/transcribe.py` line 63 derive short keys from a string or URL.
- **SHA-1 in MinHash:** `graphify/_minhash.py` line 47 uses the first 4 bytes of the digest as a hash value for similarity estimation.
- **SHA-1 in tests:** `tests/test_file_id_collision_4854.py` line 181 and `tests/test_js_import_resolution.py` line 26 recompute the salts that the production code uses.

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