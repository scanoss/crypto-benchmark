I found no uses of MD5 or SHA-1 in this repository's Rust code. The inventory has no MD5 or SHA-1 findings. It lists only SHA-256, HMAC-SHA256 and CSPRNG calls. A text search of the `.rs` files turned up four lines that mention the names, and none of them computes either hash:

- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` is a list of keyword prefixes (`"sha1:"`, `"md5:"`) that the secret filter matches against.
- `src-tauri/src/proxy/privacy_filter/secrets.rs:696` is a comment about hex strings with the length of an MD5, SHA-1 or SHA-256 digest.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178-179` is test input strings that look like MD5 and SHA-1 digests.

These are strings and a comment, not calls that perform a cryptographic operation, so I made no claims.

```json
{"claims": []}
```