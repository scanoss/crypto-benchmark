This repository uses SHA-1 and MD5 in many places. Almost all of them are safe, non-cryptographic uses. The only unsafe one is the HTTP Digest authentication code in `worked/httpx/raw/auth.py`.

**Safe uses**
- **Identifier salts and suffixes.** SHA-1 is truncated to a short hex string to make node IDs, slugs or collision suffixes. This is in `ids.py`, `export.py`, `extract.py`, `extractors/engine.py`, `go.py`, `rust.py`, `resolution.py`, `callflow_html.py`, `scip_ingest.py` and `transcribe.py`. Several of these calls pass `usedforsecurity=False`.
- **MinHash.** `_minhash.py` uses SHA-1 to build a similarity sketch.
- **MD5 for change detection.** `detect._md5_file` and the two MD5 calls in `watch.py` detect changed files and build state. The `_md5_file` docstring says "for change detection only", and `_md5_file` and `watch.py` pass `usedforsecurity=False`.
- **Tests.** Three tests compute the same hashes to match the code under test: `test_file_id_collision_4854.py`, `test_js_import_resolution.py` and `test_language_override_lifecycle.py`.

**Unsafe uses**
- `worked/httpx/raw/auth.py` lines 85–91 implement HTTP Digest authentication with MD5. They hash the password (`ha1`), the request (`ha2`), the response and a client nonce. The server relies on this digest to authenticate, so MD5 is security-relevant here. The client nonce is also derived from `time.time()`, which is predictable.

I did not report `cli.py:1877`, which only calls `_md5_file` and so is covered by the `detect.py` claim.

```json
{"claims": [
{"component":"","file":"graphify/_minhash.py","lines":[47,47],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/callflow_html.py","lines":[376,376],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/callflow_html.py","lines":[667,667],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/detect.py","lines":[2469,2469],"algorithm":"MD5","what":"hash","verdict":"safe"},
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
{"component":"","file":"graphify/watch.py","lines":[1986,1988],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"graphify/watch.py","lines":[2012,2012],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"tests/test_file_id_collision_4854.py","lines":[181,181],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"tests/test_js_import_resolution.py","lines":[26,26],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"tests/test_language_override_lifecycle.py","lines":[86,86],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"worked/httpx/raw/auth.py","lines":[85,85],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"worked/httpx/raw/auth.py","lines":[89,89],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"worked/httpx/raw/auth.py","lines":[90,90],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"worked/httpx/raw/auth.py","lines":[91,91],"algorithm":"MD5","what":"hash","verdict":"unsafe"}
]}
```