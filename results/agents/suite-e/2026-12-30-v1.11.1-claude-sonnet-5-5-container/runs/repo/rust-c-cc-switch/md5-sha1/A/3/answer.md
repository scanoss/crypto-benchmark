I found no use of MD5 or SHA-1 in this repository's Rust source. I searched all `.rs` files, ignoring case, for `md5`, `sha1` and `sha-1`. The only matches are these:

- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` is a string literal in a list of prefixes (`"sha1:"`, `"md5:"`) that the secret filter looks for.
- `src-tauri/src/proxy/privacy_filter/secrets.rs:696` is a comment about hex strings of MD5, SHA-1 and SHA-256 length.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178-179` are test input strings that contain sample digests.

None of these calls a hash function. They are data and comments, so they aren't uses and I made no claims. I didn't search for hash crates under other names, such as a `digest` or `ring` call that picks the algorithm at runtime.

```json
{"claims": []}
```