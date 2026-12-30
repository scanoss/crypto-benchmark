I found no MD5 or SHA-1 use in this repository, so there is nothing to mark safe or unsafe.

- **Inventory:** the crypto inventory has no MD5 or SHA-1 findings.
- **Source search:** a search of the Rust source found only the strings "md5" and "sha1" as text. They sit in `src-tauri/src/proxy/privacy_filter/secrets.rs` (line 66 is a prefix list, line 696 a comment about hex-string lengths) and in sample strings in `privacy_filter/tests.rs` (lines 178–179). None of these hashes anything, so they aren't uses.
- **Hash functions in use:** the hashing code uses SHA-256 (`sha2`) and HMAC-SHA-256 (`hmac`). I found no `md5` or `sha1` crate imports.

```json
{"claims": []}
```