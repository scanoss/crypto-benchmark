I found no place in this repository's Rust source that calls MD5 or SHA-1. I searched every `.rs` file, case-insensitively, for `md5`, `sha1`, `sha-1`, `Sha1` and `Md5`. That search would also catch calls such as `Sha1::new` and `md5::compute`.

The only matches are in the privacy filter, and none of them computes a hash:
- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` lists `"sha1:"` and `"md5:"` as text prefixes that the secret detector looks for.
- `src-tauri/src/proxy/privacy_filter/secrets.rs:696` is a comment about recognising hex strings of MD5, SHA-1 or SHA-256 length.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178-179` are sample strings used as test input.

Under your definition a prefix, a comment and test data are not uses, so I report no claims.

```json
{"claims": []}
```