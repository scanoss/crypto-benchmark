The repository uses MD5 or SHA-1 in many places. Every use in the project's own code is safe. The only unsafe uses are in the bundled httpx sample, `worked/httpx/raw/auth.py`.

**Safe (nothing relies on the hash for security)**
- **Change detection:** `_md5_file` in `detect.py` and the MD5 in `watch.py` compare file contents or input paths to spot changes.
- **Identifiers and salts:** SHA-1 is truncated to build node IDs, salts and short labels. This happens in `ids.py`, `extract.py`, `export.py`, `scip_ingest.py`, `transcribe.py`, `callflow_html.py`, and the `extractors` modules (`engine.py`, `go.py`, `rust.py`, `resolution.py`).
- **MinHash:** `_minhash.py` uses SHA-1 only to produce a hash value for the MinHash computation.
- **Tests:** three tests compute a SHA-1 salt or an MD5 digest to mirror these identifiers. Other test hits only call `_md5_file`, or mention MD5 or SHA-1 in text, so I did not report them.

**Unsafe**
- **Digest auth:** `worked/httpx/raw/auth.py` computes HTTP Digest authentication with MD5. The hashes cover the password (`ha1`), the request, and the final response value that the server checks. The client nonce (`cnonce`) is also an MD5 of `time.time()`, which is predictable.

I did not read the `usedforsecurity` argument as proof of safety on its own. I checked each call's purpose. Four calls have no `usedforsecurity=False` flag but are still identifier or salt uses: `export.py:668`, `extract.py:470`, `engine.py:27` and `resolution.py:1129`.

```json
{"claims": [
{"component":"","file":"_minhash.py","lines":[47,47],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"callflow_html.py","lines":[376,376],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"callflow_html.py","lines":[667,667],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"detect.py","lines":[2469,2469],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"export.py","lines":[668,668],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"extract.py","lines":[470,470],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"extractors/engine.py","lines":[27,27],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"extractors/engine.py","lines":[1557,1557],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"extractors/engine.py","lines":[7411,7412],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"extractors/engine.py","lines":[7415,7416],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"extractors/engine.py","lines":[8532,8533],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"extractors/engine.py","lines":[8536,8537],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"extractors/engine.py","lines":[8569,8570],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"extractors/engine.py","lines":[9200,9202],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"extractors/go.py","lines":[573,573],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"extractors/resolution.py","lines":[1129,1129],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"extractors/resolution.py","lines":[1312,1312],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"extractors/rust.py","lines":[456,456],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"ids.py","lines":[90,92],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"scip_ingest.py","lines":[338,338],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"transcribe.py","lines":[63,63],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"watch.py","lines":[1986,1988],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"watch.py","lines":[2012,2012],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"tests/test_file_id_collision_4854.py","lines":[181,181],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"tests/test_js_import_resolution.py","lines":[26,26],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"tests/test_language_override_lifecycle.py","lines":[86,86],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"worked/httpx/raw/auth.py","lines":[85,85],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"worked/httpx/raw/auth.py","lines":[89,89],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"worked/httpx/raw/auth.py","lines":[90,90],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"worked/httpx/raw/auth.py","lines":[91,91],"algorithm":"MD5","what":"hash","verdict":"unsafe"}
]}
```

Paths above are relative to the `graphify` directory, except the `tests/` and `worked/` ones. The working directory changed to `<workdir>/graphify` during the run, so `graphify/` is missing from the `graphify` paths. The `tests/` and `worked/` paths are relative to `<workdir>`.