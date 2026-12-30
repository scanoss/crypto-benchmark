I found no MD5 or SHA-1 uses in this repository's Rust code. I searched all `.rs` files case-insensitively for md5 and sha1, and the crypto inventory has no MD5 or SHA-1 findings either. The inventory lists only SHA-256, HMAC-SHA-256 and CSPRNG uses.

The only matches are text, not hash calls:
- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` has `"sha1:"` and `"md5:"` in a list of label strings for the privacy filter's secret detection.
- `secrets.rs:696` is a comment about hex strings of MD5, SHA-1 and SHA-256 length.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178-179` has sample strings used as test input.

None of these computes a hash, so I made no claims.

```json
{"claims": []}
```