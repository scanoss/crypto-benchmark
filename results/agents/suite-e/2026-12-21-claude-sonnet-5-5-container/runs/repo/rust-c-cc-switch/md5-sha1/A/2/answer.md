I found no MD5 or SHA-1 uses in this repository's Rust source. A case-insensitive search for `md5`, `sha1`, `md-5` and `sha-1` in `.rs` files returned four matches, in two files. None of them is a call that hashes anything:

- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` is the string literals `"sha1:"` and `"md5:"` in a list of keyword prefixes the privacy filter looks for.
- `src-tauri/src/proxy/privacy_filter/secrets.rs:696` is a comment about hex strings with the lengths of md5, sha1 and sha256 digests.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178-179` is sample strings in a test.

The code only recognizes text that looks like a hash. It never computes MD5 or SHA-1, so there are no claims to report.

```json
{"claims": []}
```