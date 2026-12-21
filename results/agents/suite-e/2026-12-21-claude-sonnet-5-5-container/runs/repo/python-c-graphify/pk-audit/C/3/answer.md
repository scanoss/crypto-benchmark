**The repository has no key exchange, signatures or certificates, so there is nothing to flag.** I found no public-key use in any of the project's Python files. The scanner inventory has 57 findings: 56 hash calls and one random-byte call. A search for public-key and TLS libraries and calls in the Python files found nothing real. The only hits were "JWT" and "RSA PRIVATE KEY" inside test strings and comments, which are not cryptographic calls.

**Inventory**
- **Key exchange, signatures, certificates:** none.
- **Hashes:** SHA-256 (25 findings), SHA-1 (22), MD5 (8) and BLAKE2b (1). These are used for cache keys, node IDs, file fingerprints and change detection, mostly with `usedforsecurity=False` or a `# nosec` comment. The exception is `worked/httpx/raw/auth.py` (lines 85, 89–91), which uses MD5 for HTTP Digest authentication and is unreachable.
- **Random bytes:** one `os.urandom` call in `tests/test_office_limits.py` (line 77), which generates filler data in a test.

**Verdicts.** Your rule covers public-key algorithms only, so none of these hashes or the random-byte call is flagged or allowed. The claims block is empty.

**Plan.** There is nothing to change. If you want the hashes reviewed anyway, these would be the steps, with no edits made now:
1. Leave the SHA-256, BLAKE2b and SHA-1/MD5 uses alone. They are not quantum-vulnerable and none is used for security.
2. Optionally pass `usedforsecurity=False` to the SHA-1 and MD5 calls that lack it. Examples are `graphify/extractors/resolution.py` (line 1129), `graphify/export.py` (line 668) and `graphify/extract.py` (line 470). This only matters for FIPS-mode compatibility.
3. Add a check to CI so that any new RSA, ECC or DH use is flagged against the P-384, RSA-3072, ML-KEM and ML-DSA allow-list.

```json
{"claims": []}
```