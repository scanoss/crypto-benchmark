I found no MD5 or SHA-1 use in this repository's own Rust source. I searched all `.rs` files, case-insensitively, for `md5`, `sha1`, `sha-1`, `Sha1` and `Md5`, and nothing matched. A broader search for hashing code found only SHA-256 and the standard library's `DefaultHasher`:

- `src-tauri/src/config/dns.rs` (line 48) and `src-tauri/src/core/runtime_bundle.rs` (line 121) use SHA-256.
- `src-tauri/src/core/validate.rs` (line 26) uses `DefaultHasher`, which is not MD5 or SHA-1.

Because there are no MD5 or SHA-1 uses, there are no claims to rate as safe or unsafe.

```json
{"claims": []}
```