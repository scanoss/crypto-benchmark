I found no MD5 or SHA-1 uses in this repository's Rust source. I searched every `.rs` file case-insensitively for `md5`, `sha1`, `sha-1`, `Sha1` and `Md5`. Four lines matched, and none of them calls a hash function:

- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` is a list of keyword prefixes (`"sha1:"`, `"md5:"`) used to recognize strings.
- `secrets.rs:696` is a comment about the length of hex strings.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178-179` are sample strings in test data.

That means there is nothing to mark as safe or unsafe.

```json
{"claims": []}
```