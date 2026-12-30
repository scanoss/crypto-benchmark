The repository doesn't use MD5 or SHA-1 anywhere. The crypto inventory has no MD5 or SHA-1 findings. It lists only SHA-256, HMAC-SHA256 and CSPRNG uses, among others. A text search of the `.rs` files found four mentions of "md5" or "sha1". All four are strings or comments, and none is a call that computes a hash:

- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` is a keyword prefix list (`"sha1:"`, `"md5:"`) used to detect secrets in text.
- `src-tauri/src/proxy/privacy_filter/secrets.rs:696` is a comment about hex strings of hash length.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178-179` are test input strings containing sample hashes.

Since none of these is a use, I report no claims.

```json
{"claims": []}
```