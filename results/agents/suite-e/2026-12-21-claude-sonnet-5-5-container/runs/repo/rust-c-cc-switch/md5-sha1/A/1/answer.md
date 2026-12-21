I found no uses of MD5 or SHA-1 in this repository's Rust source. A case-insensitive search of the `.rs` files for `md5`, `sha1` and `sha-1` returned only four matches, and none of them calls a hash function.

- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` has `"sha1:"` and `"md5:"` in a list of text prefixes, which is a string constant.
- `src-tauri/src/proxy/privacy_filter/secrets.rs:696` is a comment about recognising hex strings of MD5, SHA-1 and SHA-256 length.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178-179` has sample strings `"md5: ..."` and `"sha1: ..."` used as test input for the privacy filter.

The privacy filter appears to detect hash-like strings in text. It does not compute hashes, so there is nothing to mark safe or unsafe.

```json
{"claims": []}
```