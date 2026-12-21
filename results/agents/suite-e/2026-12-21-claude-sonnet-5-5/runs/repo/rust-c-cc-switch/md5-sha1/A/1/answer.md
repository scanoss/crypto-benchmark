I found no MD5 or SHA-1 uses in this repository's Rust source, so I'm reporting no claims.

A search of the `.rs` files for "md5" and "sha1" (case-insensitive) matched only four places:
- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` has the strings `"sha1:"` and `"md5:"`. They look like keyword prefixes for the secret-detection filter. Nothing hashes with them.
- `src-tauri/src/proxy/privacy_filter/secrets.rs:696` is a comment about hex strings of MD5, SHA-1 and SHA-256 length.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178-179` has sample strings used as test input for the filter.

I also searched for the hash types `Md5::` and `Sha1::` and the `md-5` crate name, and found nothing. `gitleaks.toml` mentions "md5" and "sha1", but it is configuration, not Rust source.

```json
{"claims": []}
```