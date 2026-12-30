I found no MD5 or SHA-1 use in this repository's Rust code. A case-insensitive search of every `.rs` file for `md5`, `sha1` and `sha-1` returned only four hits, and none of them calls a hash function:

- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` is a string literal in a list of `"sha1:"` and `"md5:"` prefixes. The privacy filter uses these to recognise hash-like text.
- `src-tauri/src/proxy/privacy_filter/secrets.rs:696` is a comment about hex strings that are 32, 40 or 64 characters long.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178-179` are sample strings in a test. They contain `md5:` and `sha1:` followed by hex.

None of these hash, verify or generate anything, so no claims are reported.

```json
{"claims": []}
```