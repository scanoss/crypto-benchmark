I found no MD5 or SHA-1 use in this repository's Rust source. The inventory has no MD5 or SHA-1 findings, and a text search of the `.rs` files found only the mentions below.

- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` lists `"sha1:"` and `"md5:"` as label strings. They are keywords the secrets scanner looks for.
- `secrets.rs:696` is a comment about recognizing hex strings of MD5, SHA-1 and SHA-256 length.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178-179` holds sample strings used as test input for that scanner.

None of these hashes anything. They are strings and comments, which don't count as uses, so I report no claims.

```json
{"claims": []}
```