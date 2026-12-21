I found no uses of MD5 or SHA-1 in this repository. The crypto inventory lists no MD5 or SHA-1 findings. Its hashes are all SHA-256 or HMAC-SHA256. A case-insensitive search of the `.rs` files for md5 and sha1 matched only these four lines:

- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` is a list of text prefixes (`"sha1:"`, `"md5:"`) that the secret filter looks for. It doesn't compute a hash.
- `src-tauri/src/proxy/privacy_filter/secrets.rs:696` is a comment about hex strings of MD5, SHA-1 and SHA-256 length.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178-179` are test strings that contain sample digests.

None of these call a hash function, so there are no claims to report.

```json
{"claims": []}
```