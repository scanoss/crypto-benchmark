I found no use of MD5 or SHA-1 in this repository's Rust source. I searched every `.rs` file, case-insensitively, for `md5`, `sha1`, `sha-1`, `Sha1` and `Md5`, which would also catch crate calls like `md5::compute` or `Sha1::new`.

All four matches are text or comments, not calls that hash anything:
- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` lists `"sha1:"` and `"md5:"` as label strings. The privacy filter uses them to recognise hash-looking values.
- `src-tauri/src/proxy/privacy_filter/secrets.rs:696` is a comment about hex strings of MD5, SHA-1 and SHA-256 length.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178-179` are sample strings in a test.

Since none of these computes a hash, none counts as a use, so I made no safe or unsafe claims.

```json
{"claims": []}
```