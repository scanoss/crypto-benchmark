I found no MD5 or SHA-1 use in this repository, so I'm reporting no claims.

I searched all 147 `.rs` files, plus the `Cargo.toml` files, for `md5`, `md-5`, `sha1`, `sha-1` and `Sha1`, ignoring case. The only hash code I found is SHA-256, through the `sha2` crate. It appears in `src-tauri/src/core/runtime_bundle.rs` and `src-tauri/src/config/dns.rs`. SHA-256 is outside the question.

```json
{"claims": []}
```