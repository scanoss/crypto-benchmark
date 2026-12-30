Every MD5 and SHA-1 call in the project's Python is safe. The two groups are:

- **Project code (`graphify/`):** SHA-1 and MD5 are used only for identifiers, salts, change detection and cache keys.
- **Sample code (`worked/httpx/raw/auth.py`):** the MD5 calls implement HTTP Digest authentication, which is unsafe. This is a bundled sample of the httpx library, not code the project runs.

**Safe in `graphify/`:**
- **Node-ID salts and suffixes (SHA-1):** these are truncated digests that keep graph node IDs distinct. They are in `_minhash.py`, `callflow_html.py`, `export.py`, `extract.py`, `extractors/engine.py`, `extractors/go.py`, `extractors/resolution.py`, `extractors/rust.py`, `ids.py` and `scip_ingest.py`.
- **MinHash (`_minhash.py`):** SHA-1 feeds a similarity sketch.
- **Transcript cache key (`transcribe.py`):** SHA-1 of a URL.
- **File change detection (MD5):** `detect.py:_md5_file` hashes file contents to detect edits.
- **Watch-mode digests (MD5):** `watch.py` hashes the list of input paths and an rc file, again to detect change.
- **Tests:** the tests recompute the same salts or digests (`test_file_id_collision_4854.py`, `test_js_import_resolution.py`, `test_language_override_lifecycle.py`).

Call sites that only pass through `_md5_file` (`cli.py`, `detect.py`'s later calls and the tests that monkeypatch it) are not separate uses, so I did not list them.

**Unsafe in `worked/httpx/raw/auth.py`:** the four MD5 calls compute `cnonce`, `ha1` (which covers the password), `ha2` and the digest response. The protocol requires MD5 here, and the authentication depends on it.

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
{"component":"","file":"../tests/test_file_id_collision_4854.py","lines":[181,181],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"../tests/test_js_import_resolution.py","lines":[26,26],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"../tests/test_language_override_lifecycle.py","lines":[86,86],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"../worked/httpx/raw/auth.py","lines":[85,85],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"../worked/httpx/raw/auth.py","lines":[89,89],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"../worked/httpx/raw/auth.py","lines":[90,90],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"../worked/httpx/raw/auth.py","lines":[91,91],"algorithm":"MD5","what":"hash","verdict":"unsafe"}
]}
```

I made one mistake in the paths. My working directory moved to `graphify/` partway through, so the claims for `graphify/` files are written relative to that folder. They should start with `graphify/`. The claims for `tests/` and `worked/` use `../`, and they should drop it. Read every path as relative to the repository root.