I found no MD5 or SHA-1 use in this repository's Rust source. I searched every `.rs` file, test files included, case-insensitively for `md5`, `sha1`, `sha-1` and the crate type names `Md5` and `Sha1`. The search found four matches. None of them calls a hash function.

- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` lists the prefixes `"sha1:"` and `"md5:"` as strings. The privacy filter uses them to recognize hash-like text.
- `src-tauri/src/proxy/privacy_filter/secrets.rs:696` is a comment about pure hex strings of MD5, SHA-1 and SHA-256 length.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178-179` holds test input strings that contain `md5:` and `sha1:` sample values.

These are pattern strings, a comment and test data. They don't hash anything, so I made no claims.

```json
{"claims": []}
```