I found no use of MD5 or SHA-1 in this repository's Rust code. The inventory returned no MD5 or SHA-1 findings. A direct search of the `.rs` and `.toml` files under `src-tauri` found no MD5 or SHA-1 hashing calls or crates (`Md5`, `Sha1`, `md5::`, `sha1::`, `sha1_smol`, `md-5`).

The only mentions are text, not hash operations:
- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` has the string prefixes `"sha1:"` and `"md5:"`. The privacy filter uses them to recognise hash-looking text.
- `src-tauri/src/proxy/privacy_filter/secrets.rs:696` is a comment about hex strings of MD5, SHA-1 and SHA-256 length.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178-179` has sample hash strings used as test data.

None of these calls MD5 or SHA-1, so I have no claims to report.

```json
{"claims": []}
```