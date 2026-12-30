The repository has no key exchange, signature, or certificate code, so nothing is flagged. Every cryptographic call I found is a hash used for IDs, cache keys or change detection.

**Plan.** No changes are needed. Because nothing is flagged, I changed nothing.

**Method.** I searched all `.py` files, tests included. I looked for TLS, SSH, JWT, NaCl, `cryptography`, PyCryptodome and `oqs` imports. I also looked for key generation, `.sign(` / `.verify(` calls, PEM loading and X.509 handling. The only hits were unrelated prose such as "serialization" and `Math.sign` inside a JavaScript string in a test.

**What does exist.** The hashes are SHA-1, SHA-256, MD5 and BLAKE2b. The matches below were not exhaustive (the first search was capped at 200 results), so this is a sample of the sites I saw, not a complete count. Hashes are not public-key algorithms, so I labelled them "allowed" and did not flag them. SHA-1 and MD5 would still be worth a look if you ever audit hash strength. The `id_rsa` / `id_ed25519` strings in `detect.py:146` are filename patterns for skipping secret files, not cryptographic calls, so I did not report them.

```json
{"claims": [
{"component": "", "file": "graphify/_minhash.py", "lines": [47, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "graphify/cache.py", "lines": [78, 78], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "graphify/cache.py", "lines": [163, 163], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "graphify/cache.py", "lines": [620, 620], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "graphify/cache.py", "lines": [1075, 1075], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "graphify/callflow_html.py", "lines": [376, 376], "algorithm": "SHA-1", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "graphify/callflow_html.py", "lines": [667, 667], "algorithm": "SHA-1", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "graphify/cli.py", "lines": [1205, 1205], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "graphify/detect.py", "lines": [2469, 2469], "algorithm": "MD5", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "graphify/detect.py", "lines": [917, 917], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "graphify/export.py", "lines": [668, 668], "algorithm": "SHA-1", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "graphify/extract.py", "lines": [470, 470], "algorithm": "SHA-1", "what": "hash", "verdict": "allowed"}
]}
```