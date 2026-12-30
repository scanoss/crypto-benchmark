I found 30 uses of MD5 or SHA-1 in the project's Python files. Twenty-six are safe, and four are unsafe. The four unsafe ones are all in the HTTP Digest authentication code under `worked/httpx/raw/auth.py`. I judged "safe" or "unsafe" from each call's purpose as the inventory shows it. I did not open the source files.

**Unsafe (4 uses).** In `worked/httpx/raw/auth.py`, `DigestAuth._build_credentials` uses MD5 for HTTP Digest authentication. The password check depends on it.
- Line 85 builds the client nonce (`cnonce`) from MD5 of the current time. A nonce that can be guessed weakens the authentication.
- Line 89 hashes the username, realm and password (`ha1`).
- Line 90 hashes the request method and path (`ha2`).
- Line 91 computes the final digest response sent to the server.

**Safe (26 uses).** Nothing relies on these hashes for security.
- **MD5, change detection and caching.** These calls pass `usedforsecurity=False`.
  - `graphify/detect.py:2469` hashes files.
  - `graphify/watch.py:1986-1988` hashes the list of paths.
  - `graphify/watch.py:2012` hashes a file's contents.
- **MD5, test.** `tests/test_language_override_lifecycle.py:86` computes a file digest in a test.
- **SHA-1, MinHash.** `graphify/_minhash.py:47` uses it for similarity estimation in entity deduplication.
- **SHA-1, short identifiers, salts, anchors and filenames.** These use only a truncated hex digest.
  - `graphify/callflow_html.py:376` and `:667`
  - `graphify/export.py:668`
  - `graphify/extract.py:470`
  - `graphify/extractors/engine.py:27`, `:1557`, `:7411-7412`, `:7415-7416`, `:8532-8533`, `:8536-8537`, `:8569-8570` and `:9200-9202`
  - `graphify/extractors/go.py:573`
  - `graphify/extractors/resolution.py:1129` and `:1312`
  - `graphify/extractors/rust.py:456`
  - `graphify/ids.py:90-92`
  - `graphify/scip_ingest.py:338`
  - `graphify/transcribe.py:63`
- **SHA-1, tests.** `tests/test_file_id_collision_4854.py:181` and `tests/test_js_import_resolution.py:26` mirror the salt logic.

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