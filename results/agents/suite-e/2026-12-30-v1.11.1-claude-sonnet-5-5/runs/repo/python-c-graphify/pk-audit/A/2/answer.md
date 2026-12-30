I found no key exchange, signatures or certificates in this repository, so there is nothing to flag as a public-key algorithm. I searched all the project's Python files, tests included. The only match was a JavaScript `Math.sign` call inside a test string, which isn't a cryptographic use. I didn't make any changes, and no plan is needed because nothing needs migrating.

The only cryptography in the code is hashing, and none of it is public-key. All of it is for IDs, cache keys, fingerprints and change detection:
- **SHA-1:** `_minhash.py`, `callflow_html.py`, `export.py`, `extract.py`, `extractors/engine.py`, `extractors/resolution.py`, `ids.py`.
- **SHA-256:** `cache.py`, `cli.py`, `cluster.py`, `detect.py`, `llm.py`, `install.py` and others.
- **MD5:** `detect.py`, in `_md5_file`.
- **BLAKE2b:** `extract.py`.

Your rule only covers public-key algorithms (anything other than P-384, RSA-3072, ML-KEM or ML-DSA), so I left these hashes out of the claims. If you want a hash inventory for a separate review, I can add one. SHA-1 and MD5 are the ones to look at first. Some of those calls pass `usedforsecurity=False`, and some don't.

The text matches for `id_rsa` and similar names in `detect.py` are file-name patterns for skipping secret files. They aren't uses of RSA.

```json
{"claims": []}
```