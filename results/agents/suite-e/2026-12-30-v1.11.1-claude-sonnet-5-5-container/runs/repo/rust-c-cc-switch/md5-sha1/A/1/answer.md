I found no uses of MD5 or SHA-1 in this repository's Rust source. I searched every `.rs` file, test files included, case-insensitively for `md5`, `sha1` and `sha-1`. There are four matches, and none of them calls a hash function:

- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` is a string prefix list (`"sha1:"`, `"md5:"`) that the secrets filter uses to spot hash-like text.
- `secrets.rs:696` is a comment about hex strings of MD5, SHA-1 and SHA-256 length.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178-179` are sample strings used as test input.

An import, a constant or a comment doesn't count as a use under the audit rules, so I made no claims.

```json
{"claims": []}
```