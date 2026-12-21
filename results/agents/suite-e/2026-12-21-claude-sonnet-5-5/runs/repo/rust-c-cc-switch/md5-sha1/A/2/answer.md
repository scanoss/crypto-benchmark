I found no MD5 or SHA-1 uses in this repository's Rust source. A search of the `.rs` files for md5 and sha1 (any case, including `Sha1` and `Md5`) matched only text, never a call that computes a hash:

- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` has `"sha1:"` and `"md5:"` in a list of keyword prefixes.
- `src-tauri/src/proxy/privacy_filter/secrets.rs:696` is a comment about hex strings of MD5, SHA-1 and SHA-256 length.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178-179` has sample strings used as test data.

Under your definition, constants, comments and configuration values are not uses. So I report no claims, and there is nothing to mark safe or unsafe.

```json
{"claims": []}
```